-- Ekstensi wajib untuk citext (email/username case-insensitive) dan pg_trgm (pencarian soal/post)
CREATE EXTENSION IF NOT EXISTS citext;
CREATE EXTENSION IF NOT EXISTS pg_trgm;
