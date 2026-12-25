-- Indeks trigram untuk pencarian soal & postingan (PRD F-Q-03, F-SO-05)
CREATE INDEX IF NOT EXISTS questions_stem_trgm_idx ON questions USING gin (stem gin_trgm_ops);
CREATE INDEX IF NOT EXISTS posts_body_trgm_idx ON posts USING gin (body gin_trgm_ops);
