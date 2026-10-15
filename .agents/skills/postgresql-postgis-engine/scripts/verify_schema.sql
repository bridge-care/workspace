SELECT extname, extversion FROM pg_extension WHERE extname IN ('uuid-ossp', 'btree_gist', 'postgis');
SELECT conname, contype FROM pg_constraint WHERE conname = 'exclude_provider_overlapping_confirmed_bookings';
