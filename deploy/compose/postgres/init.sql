-- Runs once, on an empty volume. Logto keeps its own database; every Golan
-- service owns a schema inside "golan", created by its own migrations (§8a).
CREATE DATABASE logto;
