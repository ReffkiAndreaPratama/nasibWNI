package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Importer soal berlisensi/orisinal milik pemilik proyek.
// TIDAK melakukan scraping atau menyalin bank soal pihak lain.
// Format input: array JSON [{categoryCode, topicSlug, difficulty, stem, options:[{key,text}], correctKey, explanation}]
type In struct {
	CategoryCode string              `json:"categoryCode"`
	TopicSlug    string              `json:"topicSlug"`
	Difficulty   string              `json:"difficulty"`
	Stem         string              `json:"stem"`
	Options      []map[string]string `json:"options"`
	CorrectKey   string              `json:"correctKey"`
	Explanation  string              `json:"explanation"`
}

func main() {
	file := flag.String("file", "", "Path file JSON berisi array soal")
	source := flag.String("source", "", "Sumber/lisensi soal (wajib, dicatat di reference_note)")
	publish := flag.Bool("publish", false, "Publikasikan langsung (default: status REVIEW)")
	flag.Parse()

	if *file == "" || strings.TrimSpace(*source) == "" {
		log.Fatal("Usage: import-questions -file soal.json -source 'Orisinal pemilik proyek / lisensi CC-BY' [-publish]")
	}
	raw, err := os.ReadFile(*file)
	if err != nil {
		log.Fatal(err)
	}
	var items []In
	if err := json.Unmarshal(raw, &items); err != nil {
		log.Fatalf("JSON tidak valid: %v", err)
	}
	db, err := pgxpool.New(context.Background(), os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	var adminID string
	if err := db.QueryRow(context.Background(), `SELECT id::text FROM users WHERE role='SUPER_ADMIN' AND deleted_at IS NULL ORDER BY created_at LIMIT 1`).Scan(&adminID); err != nil {
		log.Fatal("Super Admin belum ada; jalankan /usr/local/bin/seed terlebih dahulu")
	}

	status := "REVIEW"
	if *publish {
		status = "PUBLISHED"
	}
	inserted, skipped := 0, 0
	for _, it := range items {
		if len(it.Stem) < 10 || len(it.Explanation) < 5 || len(it.Options) != 5 || !strings.Contains("ABCDE", it.CorrectKey) || len(it.CorrectKey) != 1 {
			log.Printf("lewati soal tidak valid: %.60s", it.Stem)
			skipped++
			continue
		}
		opts, err := json.Marshal(it.Options)
		if err != nil {
			skipped++
			continue
		}
		note := fmt.Sprintf("Sumber: %s", *source)
		tag, err := db.Exec(context.Background(), `INSERT INTO questions (category_id, topic_id, difficulty, stem, options, correct_key, explanation,
			reference_note, status, created_by, reviewed_by)
			SELECT qc.id, qt.id, $1, $2, $3, $4, $5, $6, $7, $8, $8
			FROM question_categories qc JOIN question_topics qt ON qt.category_id=qc.id
			WHERE qc.code::text=$9 AND qt.slug=$10
			AND NOT EXISTS (SELECT 1 FROM questions WHERE stem=$2)`,
			it.Difficulty, it.Stem, opts, it.CorrectKey, it.Explanation, note, status, adminID, it.CategoryCode, it.TopicSlug)
		if err != nil || tag.RowsAffected() == 0 {
			skipped++
			continue
		}
		inserted++
	}
	log.Printf("Import selesai: %d soal ditambahkan (%s), %d dilewati/duplikat.", inserted, status, skipped)
}
