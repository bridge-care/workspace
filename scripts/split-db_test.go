package main

import (
	"os"
	"strings"
	"testing"
)

func TestSplitDatabase(t *testing.T) {
	if os.Getenv("SPLIT_TEST_DATABASE_URL") == "" {
		t.Skip("PostgreSQL sementara belum disiapkan")
	}
	env := func(key string) string {
		if key == "SPLIT_SOURCE_DATABASE_URL" {
			return os.Getenv("SPLIT_TEST_DATABASE_URL")
		}
		return os.Getenv(key)
	}
	t.Run("sumber sama dengan tujuan", func(t *testing.T) {
		same := func(key string) string {
			if key == "SPLIT_SOURCE_DATABASE_URL" {
				return env("SPLIT_IDENTITY_DATABASE_URL")
			}
			return env(key)
		}
		err := split(same, func(map[string]string) error { t.Fatal("republish tidak boleh dipanggil"); return nil })
		if err == nil || !strings.Contains(err.Error(), "sama dengan salah satu tujuan") {
			t.Fatalf("sumber yang sama harus ditolak: %v", err)
		}
	})
	t.Run("salin ledger dan lanjutkan sequence", func(t *testing.T) {
		published := false
		err := split(env, func(dest map[string]string) error {
			for _, d := range domains {
				next, err := psql(t.TempDir(), dest[d.name], "SELECT nextval('public.outbox_seq_seq');")
				if err != nil || next != "43" {
					t.Fatalf("sequence %s = %s (%v), ingin 43", d.name, next, err)
				}
			}
			got, err := psql(t.TempDir(), dest["payment"], ledgerTotal+";")
			if err != nil || got != "98.75" {
				t.Fatalf("total ledger = %s (%v), ingin 98.75", got, err)
			}
			got, err = psql(t.TempDir(), dest["identity"], "SELECT count(*) FROM public.identity_attachment_grants;")
			if err != nil || got != "1" {
				t.Fatalf("hak lampiran identity = %q (%v), ingin 1", got, err)
			}
			got, err = psql(t.TempDir(), dest["ambulance"], "SELECT ST_AsText(current_location) FROM public.ambulance_fleets; SELECT count(*) FROM public.outbox;")
			if err != nil || got != "POINT(106.82 -6.17)\n0" {
				t.Fatalf("posisi armada atau outbox salah: %q (%v)", got, err)
			}
			published = true
			return nil
		})
		if err != nil || !published {
			t.Fatalf("split-db: %v; callback = %v", err, published)
		}
	})
	t.Run("perubahan sumber terdeteksi", func(t *testing.T) {
		dir, source := t.TempDir(), env("SPLIT_SOURCE_DATABASE_URL")
		snapshot, err := psql(dir, source, beginSource+sourceFingerprint()+"COMMIT;")
		if err != nil {
			t.Fatal(err)
		}
		if err = verifySource(dir, source, snapshot); err != nil {
			t.Fatalf("sumber tanpa perubahan harus diterima: %v", err)
		}
		for _, key := range []string{"users", "ledger", "outbox"} {
			t.Run(key, func(t *testing.T) {
				lines := strings.Split(snapshot, "\n")
				for i, line := range lines {
					if strings.HasPrefix(line, key+"|") {
						lines[i] = key + "|987654321"
					}
				}
				err := verifySource(dir, source, strings.Join(lines, "\n"))
				if err == nil || err.Error() != "sumber masih ditulis; kosongkan semua database tujuan dan ulangi pemindahan" {
					t.Fatalf("perbedaan %s harus menghentikan pemindahan: %v", key, err)
				}
			})
		}
	})
	t.Run("tujuan berisi data ditolak", func(t *testing.T) {
		err := split(env, func(map[string]string) error { t.Fatal("republish tidak boleh dipanggil"); return nil })
		if err == nil || !strings.Contains(err.Error(), "tujuan tidak kosong: users") {
			t.Fatalf("tujuan berisi data harus ditolak: %v", err)
		}
	})
}
