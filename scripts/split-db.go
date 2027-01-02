package main

import (
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

type domain struct {
	name, tables, rebuild string
	commands              [][]string
}

var domains = []domain{
	{"identity", "users user_profiles healthcare_providers uploaded_files identity_attachment_grants", "", [][]string{{"republish", "users,providers,files"}}},
	{"booking", "service_catalogs provider_services home_care_bookings home_care_action_summaries", "booking_users booking_providers", [][]string{{"republish", "orders"}}},
	{"consultation", "consultations consultation_messages doctor_schedules", "consultation_users consultation_providers consultation_files", [][]string{{"republish", "orders"}}},
	{"ambulance", "ambulance_coverage_areas ambulance_fleets ambulance_requests ambulance_telemetry_locations", "ambulance_users", [][]string{{"republish", "orders"}, {"republish", "fleets"}}},
	{"payment", "payments payment_webhook_events financial_ledger_entries", "ledger_opening_balance payment_orders", [][]string{{"ledger-opening-balance"}, {"republish", "ledger"}}},
	{"notification", "device_tokens notification_logs notification_deliveries notification_push_receipts", "notification_users notification_orders", nil},
	{"reporting", "audit_logs", "reporting_orders reporting_providers reporting_fleets reporting_ledger", nil},
}

const ledgerTotal = "SELECT coalesce(sum(CASE WHEN entry_type = 'CREDIT' THEN amount ELSE -amount END), 0) FROM public.financial_ledger_entries"
const beginTarget = "BEGIN; SET LOCAL lock_timeout = '5s'; SET LOCAL datestyle = 'ISO, YMD'; SET LOCAL intervalstyle = 'postgres';\n"
const beginSource = "BEGIN ISOLATION LEVEL REPEATABLE READ READ ONLY; SET LOCAL lock_timeout = '5s'; SET LOCAL datestyle = 'ISO, YMD'; SET LOCAL intervalstyle = 'postgres';\n"

var plain = regexp.MustCompile(`^[a-z_][a-z0-9_]*(,[a-z_][a-z0-9_]*)*$`)
var count = regexp.MustCompile(`^[0-9]+$`)
var money = regexp.MustCompile(`^-?[0-9]+(?:\.[0-9]+)?$`)
var splitError = regexp.MustCompile(`^ERROR: +((?:tujuan tidak kosong: [a-z_]+|tujuan memuat tabel di luar kepemilikan layanan|outbox sumber belum terkirim|jumlah baris berbeda: [a-z_]+|total ledger berbeda))$`)

func main() {
	if err := split(os.Getenv, republish); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func split(env func(string) string, publish func(map[string]string) error) error {
	source := env("SPLIT_SOURCE_DATABASE_URL")
	if source == "" {
		return fmt.Errorf("isi SPLIT_SOURCE_DATABASE_URL")
	}
	dest := make(map[string]string)
	for _, d := range domains {
		key := "SPLIT_" + strings.ToUpper(d.name) + "_DATABASE_URL"
		dest[d.name] = env(key)
		if dest[d.name] == "" {
			return fmt.Errorf("isi %s", key)
		}
	}
	tmp, err := os.MkdirTemp("", "bridgecare-split-")
	if err != nil {
		return fmt.Errorf("buat direktori sementara: %w", err)
	}
	defer os.RemoveAll(tmp)

	sourceName, err := psql(tmp, source, "SELECT current_database();")
	if err != nil {
		return fmt.Errorf("periksa database sumber: %w", err)
	}
	for _, d := range domains {
		if sourceName == d.name {
			return fmt.Errorf("database sumber bernama %s, sama dengan salah satu tujuan", d.name)
		}
	}

	cols := make(map[string]string)
	for _, d := range domains {
		name, err := psql(tmp, dest[d.name], "SELECT current_database();")
		if err != nil || name != d.name {
			return fmt.Errorf("koneksi tujuan %s harus menunjuk ke database %s", d.name, d.name)
		}
		if _, err := psql(tmp, dest[d.name], beginTarget+emptyTarget(d)+"ROLLBACK;"); err != nil {
			return fmt.Errorf("tujuan %s harus sudah dimigrasikan dan tabelnya kosong: %w", d.name, err)
		}
		for _, table := range strings.Fields(d.tables) {
			query := fmt.Sprintf("SELECT string_agg(attname, ',' ORDER BY attname) FROM pg_attribute WHERE attrelid = 'public.%s'::regclass AND attnum > 0 AND NOT attisdropped AND attgenerated = '' AND attidentity = '';", table)
			srcCols, srcErr := psql(tmp, source, beginSource+query+"ROLLBACK;")
			dstCols, dstErr := psql(tmp, dest[d.name], query)
			if srcErr != nil || dstErr != nil || srcCols != dstCols || !plain.MatchString(srcCols) {
				return fmt.Errorf("kolom yang dapat disalin tidak sama pada tabel %s", table)
			}
			cols[table] = srcCols
		}
	}

	var dump strings.Builder
	dump.WriteString(beginSource + require("NOT EXISTS (SELECT FROM public.outbox WHERE published_at IS NULL)", "outbox sumber belum terkirim"))
	for _, d := range domains {
		for _, table := range strings.Fields(d.tables) {
			fmt.Fprintf(&dump, "\\copy (SELECT %s FROM public.%s) TO '%s.csv' WITH (FORMAT csv, ENCODING 'UTF8')\n", cols[table], table, table)
		}
	}
	dump.WriteString(sourceFingerprint() + "COMMIT;\n")
	raw, err := psql(tmp, source, dump.String())
	if err != nil {
		return fmt.Errorf("ekspor snapshot gagal; periksa migrasi dan pastikan outbox sumber sudah terkirim: %w", err)
	}
	values := make(map[string]string)
	for _, line := range strings.Split(raw, "\n") {
		key, value, ok := strings.Cut(line, "|")
		if ok {
			values[key] = value
		}
	}
	if !count.MatchString(values["outbox"]) || !money.MatchString(values["ledger"]) {
		return fmt.Errorf("snapshot tidak memuat total ledger dan batas sequence yang valid")
	}
	for table := range cols {
		if !count.MatchString(values[table]) {
			return fmt.Errorf("snapshot tidak memuat jumlah baris %s yang valid", table)
		}
	}

	for _, d := range domains {
		var load strings.Builder
		load.WriteString(beginTarget + emptyTarget(d))
		if d.name == "ambulance" {
			load.WriteString("ALTER TABLE public.ambulance_fleets DISABLE TRIGGER ambulance_fleet_changed;\n")
		}
		for _, table := range strings.Fields(d.tables) {
			fmt.Fprintf(&load, "\\copy public.%s (%s) FROM '%s.csv' WITH (FORMAT csv, ENCODING 'UTF8')\n", table, cols[table], table)
		}
		if d.name == "ambulance" {
			load.WriteString("ALTER TABLE public.ambulance_fleets ENABLE TRIGGER ambulance_fleet_changed;\n")
		}
		for _, table := range strings.Fields(d.tables) {
			load.WriteString(require(fmt.Sprintf("(SELECT count(*) FROM public.%s) = %s", table, values[table]), "jumlah baris berbeda: "+table))
		}
		if d.name == "payment" {
			load.WriteString(require(fmt.Sprintf("(%s) = %s", ledgerTotal, values["ledger"]), "total ledger berbeda"))
		}
		fmt.Fprintf(&load, "ALTER SEQUENCE public.outbox_seq_seq RESTART WITH %s;\nCOMMIT;\n", values["outbox"])
		if _, err := psql(tmp, dest[d.name], load.String()); err != nil {
			return fmt.Errorf("impor %s dibatalkan; database yang sudah dilaporkan selesai tetap berisi data: %w", d.name, err)
		}
		fmt.Printf("Impor dan pemeriksaan %s selesai.\n", d.name)
	}
	if err := verifySource(tmp, source, raw); err != nil {
		return err
	}
	return publish(dest)
}

func sourceFingerprint() string {
	var query strings.Builder
	for _, d := range domains {
		for _, table := range strings.Fields(d.tables) {
			fmt.Fprintf(&query, "SELECT '%s|' || count(*) FROM public.%s;\n", table, table)
		}
	}
	fmt.Fprintf(&query, "SELECT 'ledger|' || (%s);\n", ledgerTotal)
	query.WriteString("SELECT 'outbox|' || (greatest((SELECT last_value FROM public.outbox_seq_seq), coalesce((SELECT max(seq) FROM public.outbox), 0)) + 1);\n")
	return query.String()
}

func verifySource(dir, source, snapshot string) error {
	current, err := psql(dir, source, beginSource+sourceFingerprint()+"COMMIT;")
	if err != nil {
		return fmt.Errorf("sumber tidak dapat diperiksa ulang; kosongkan semua database tujuan dan ulangi pemindahan: %w", err)
	}
	if current != snapshot {
		return fmt.Errorf("sumber masih ditulis; kosongkan semua database tujuan dan ulangi pemindahan")
	}
	return nil
}

func emptyTarget(d domain) string {
	tables := strings.Fields(d.tables + " " + d.rebuild + " outbox inbox dead_events")
	known := "'" + strings.Join(tables, "','") + "','schema_migrations'"
	var sql strings.Builder
	sql.WriteString(require(`NOT EXISTS (
		SELECT FROM pg_class c
		WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r','p','f')
		AND c.relname NOT IN (`+known+`)
		AND NOT EXISTS (
			SELECT FROM pg_depend d WHERE d.classid = 'pg_class'::regclass AND d.objid = c.oid
			AND d.refclassid = 'pg_extension'::regclass AND d.deptype = 'e'
		)
	)`, "tujuan memuat tabel di luar kepemilikan layanan"))
	for _, table := range tables {
		fmt.Fprintf(&sql, "LOCK TABLE public.%s IN ACCESS EXCLUSIVE MODE;\n", table)
		sql.WriteString(require("NOT EXISTS (SELECT FROM public."+table+")", "tujuan tidak kosong: "+table))
	}
	return sql.String()
}

func require(condition, message string) string {
	return fmt.Sprintf("DO $check$ BEGIN IF NOT (%s) THEN RAISE EXCEPTION '%s'; END IF; END $check$;\n", condition, message)
}

func psql(dir, dsn, sql string) (string, error) {
	connection, err := url.Parse(dsn)
	if err != nil || (connection.Scheme != "postgresql" && connection.Scheme != "postgres") || connection.User == nil || connection.User.Username() == "" || connection.Hostname() == "" || strings.Contains(connection.Hostname(), ",") || connection.Fragment != "" {
		return "", fmt.Errorf("gunakan URL PostgreSQL dengan pengguna, satu host dan nama database")
	}
	database := strings.TrimPrefix(connection.Path, "/")
	if database == "" || strings.ContainsAny(database, "/\x00") {
		return "", fmt.Errorf("nama database pada URL PostgreSQL tidak valid")
	}
	settings, err := url.ParseQuery(connection.RawQuery)
	if err != nil {
		return "", fmt.Errorf("parameter koneksi PostgreSQL tidak valid")
	}
	cmd := exec.Command("psql", "-X", "-w", "-qAt", "-v", "ON_ERROR_STOP=1", "-v", "VERBOSITY=terse")
	cmd.Dir = dir
	for _, entry := range os.Environ() {
		if !strings.HasPrefix(strings.ToUpper(entry), "PG") {
			cmd.Env = append(cmd.Env, entry)
		}
	}
	password, _ := connection.User.Password()
	cmd.Env = append(cmd.Env, "PGHOST="+connection.Hostname(), "PGPORT="+connection.Port(), "PGDATABASE="+database, "PGUSER="+connection.User.Username(), "PGPASSWORD="+password, "PGCLIENTENCODING=UTF8", "PGCONNECT_TIMEOUT=5")
	for key, values := range settings {
		switch key {
		case "sslmode", "sslrootcert", "sslcert", "sslkey":
			if len(values) == 1 {
				cmd.Env = append(cmd.Env, "PG"+strings.ToUpper(key)+"="+values[0])
				continue
			}
		}
		return "", fmt.Errorf("URL hanya menerima sslmode, sslrootcert, sslcert dan sslkey tanpa pengulangan")
	}
	cmd.Stdin = strings.NewReader(sql)
	out, err := cmd.Output()
	if err != nil {
		if fail, ok := err.(*exec.ExitError); ok {
			for _, line := range strings.Split(string(fail.Stderr), "\n") {
				if match := splitError.FindStringSubmatch(strings.TrimSpace(line)); match != nil {
					return "", fmt.Errorf("%s", match[1])
				}
			}
		}
		return "", fmt.Errorf("psql gagal (%w); rincian tidak dicetak agar nilai dan DSN tidak bocor", err)
	}
	return strings.TrimSpace(string(out)), nil
}

func republish(dest map[string]string) error {
	for _, d := range domains {
		for _, args := range d.commands {
			cmd := exec.Command("go", append([]string{"run", "-mod=readonly", "-p", "2", "./services/" + d.name + "/cmd"}, args...)...)
			cmd.Dir = filepath.Join(".", "backend")
			cmd.Env = append(os.Environ(), "DATABASE_URL="+dest[d.name])
			if err := cmd.Run(); err != nil {
				return fmt.Errorf("%s %s gagal (%w); impor sudah tersimpan. Lanjutkan perintah yang gagal dari backend/ setelah penyebab diperiksa", d.name, strings.Join(args, " "), err)
			}
			fmt.Printf("%s %s selesai.\n", d.name, strings.Join(args, " "))
		}
	}
	return nil
}
