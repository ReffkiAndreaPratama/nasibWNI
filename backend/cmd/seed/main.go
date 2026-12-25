package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"log"
	"os"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/argon2"
)

type topicSeed struct{ code, name string }

var topics = []topicSeed{
	{"TWK", "Pancasila"}, {"TWK", "UUD 1945"}, {"TWK", "NKRI"}, {"TWK", "Bhinneka Tunggal Ika"},
	{"TWK", "Sistem Hukum Indonesia"}, {"TWK", "Wawasan Kepemimpinan"}, {"TWK", "Sejarah Kebangsaan"},
	{"TIU", "Kemampuan Verbal"}, {"TIU", "Penalaran Analogi"}, {"TIU", "Silogisme"}, {"TIU", "Deret Angka"},
	{"TIU", "Perbandingan Kuantitatif"}, {"TIU", "Soal Cerita"}, {"TIU", "Kecukupan Data"},
	{"TIU", "Pemecahan Masalah Figural"}, {"TIU", "Verbal Analitis"},
	{"TKP", "Integritas"}, {"TKP", "Kerja Sama"}, {"TKP", "Komunikasi"}, {"TKP", "Orientasi Pelayanan"},
	{"TKP", "Komitmen pada Tugas"}, {"TKP", "Daya Juang"}, {"TKP", "Inisiatif"}, {"TKP", "Kepemimpinan"},
	{"TKP", "Pemahaman Situasi"}, {"TKP", "Pengambilan Keputusan"}, {"TKP", "Manajemen Diri"},
}

type sample struct {
	code, topic, difficulty, stem, correct, explanation string
	opts                                                [5]string
}

// SOAL CONTOH ORISINAL untuk uji fungsi (bukan salinan bank soal pihak lain).
var samples = []sample{
	{"TWK", "Pancasila", "MUDAH", "Seorang ASN menolak pelonggaran aturan untuk kerabatnya meski tanpa pengawasan. Sikap ini mencerminkan sila Pancasila...", "E",
		"Menolak perlakuan istimewa dan menjaga keadilan bagi seluruh warga mencerminkan sila kelima, Keadilan Sosial.",
		[5]string{"Ketuhanan YME", "Kemanusiaan yang adil dan beradab", "Persatuan Indonesia", "Kerakyatan yang dipimpin hikmat", "Keadilan sosial bagi seluruh rakyat Indonesia"}},
	{"TWK", "Bhinneka Tunggal Ika", "MUDAH", "Semboyan nasional Bhinneka Tunggal Ika berarti...", "A",
		"Berbeda-beda tetapi tetap satu jua.",
		[5]string{"Berbeda-beda tetapi tetap satu", "Satu untuk semua", "Persatuan tanpa perbedaan", "Mengutamakan keseragaman", "Berpisah dalam kesatuan"}},
	{"TWK", "UUD 1945", "SEDANG", "Pasal 31 UUD 1945 mengamanatkan pemerintah memajukan...", "C",
		"Sistem pendidikan nasional dengan akses merata dan bermutu.",
		[5]string{"Kewajiban kerja bagi warga", "Pembiayaan swasta semata", "Sistem pendidikan nasional", "Pembatasan jenjang pendidikan", "Penyeragaman kurikulum daerah"}},
	{"TWK", "Sejarah Kebangsaan", "MUDAH", "Proklamasi Kemerdekaan Republik Indonesia dibacakan pada tanggal...", "A",
		"Proklamasi dibacakan pada 17 Agustus 1945.",
		[5]string{"17 Agustus 1945", "18 Agustus 1945", "1 Juni 1945", "10 November 1945", "20 Mei 1908"}},
	{"TIU", "Deret Angka", "MUDAH", "Lanjutkan pola deret: 3, 6, 11, 18, 27, ...", "B",
		"Selisih 3, 5, 7, 9, sehingga selisih berikutnya 11 → 27 + 11 = 38.",
		[5]string{"36", "38", "40", "42", "44"}},
	{"TIU", "Kemampuan Verbal", "MUDAH", "Sinonim paling tepat untuk kata \"konsisten\" adalah...", "B",
		"Konsisten berarti tetap, ajek, tidak berubah-ubah.",
		[5]string{"Berubah-ubah", "Tetap dan menentu", "Ragu-ragu", "Sementara", "Berlawanan"}},
	{"TIU", "Penalaran Analogi", "SEDANG", "BUKU : BACAAN = LAGU : ...", "B",
		"Buku adalah objek yang dibaca; lagu adalah objek yang didengar.",
		[5]string{"Penyanyi", "Dengaran", "Notasi", "Konser", "Penulis"}},
	{"TIU", "Soal Cerita", "SEDANG", "Andi menyelesaikan 24 soal dalam 30 menit. Dengan ritme sama, berapa soal dalam 50 menit?", "C",
		"Kecepatan 24/30 = 0,8 soal per menit; 0,8 × 50 = 40 soal.",
		[5]string{"30 soal", "36 soal", "40 soal", "42 soal", "48 soal"}},
	{"TKP", "Integritas", "MUDAH", "Menemukan kesalahan input kecil yang tidak terlihat atasan. Tindakan terbaik...", "B",
		"Integritas ASN menuntut kejujuran dan perbaikan data meski kesalahan tampak kecil.",
		[5]string{"Dibiarkan karena kecil", "Diperbaiki dan dilaporkan sesuai prosedur", "Ditutupi agar penilaian baik", "Diserahkan tanpa keterangan", "Menunggu orang lain menyadari"}},
	{"TKP", "Kerja Sama", "SEDANG", "Rekan tim terlambat mengumpulkan bagian tugas sehingga deadline terancam. Langkah paling konstruktif...", "C",
		"Komunikasi empati dan pembagian ulang beban menjaga target sekaligus hubungan kerja.",
		[5]string{"Mengadukan sebelum bicara", "Mengambil alih tanpa komunikasi", "Menghubungi rekan, memahami hambatan & membagi ulang beban", "Membiarkan saja", "Menyalahkan di depan tim"}},
	{"TKP", "Orientasi Pelayanan", "MUDAH", "Warga datang dengan nada kesal karena antrean panjang. Sikap pertama yang paling tepat...", "C",
		"Orientasi pelayanan mengutamakan empati, komunikasi tenang, dan solusi.",
		[5]string{"Membalas dengan nada keras", "Menjelaskan aturan dengan datar", "Menyapa ramah, mengakui ketidaknyamanan, membantu informasi", "Menyuruh pulang", "Mengabaikan keluhan"}},
	{"TKP", "Manajemen Diri", "MUDAH", "Dua tugas mendesak datang pada waktu bersamaan. Langkah awal paling efektif...", "C",
		"Prioritas berbasis urgensi/dampak plus komunikasi menjaga akuntabilitas.",
		[5]string{"Mengerjakan yang paling mudah", "Mengabaikan salah satu", "Mengurutkan urgensi & dampak lalu mengomunikasikan penjadwalan", "Menunggu atasan memilihkan", "Mengerjakan keduanya tanpa rencana"}},
}

func main() {
	ctx := context.Background()
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		log.Fatal("DATABASE_URL wajib diisi")
	}
	db, err := pgxpool.New(ctx, url)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	email := os.Getenv("SEED_ADMIN_EMAIL")
	username := os.Getenv("SEED_ADMIN_USERNAME")
	password := os.Getenv("SEED_ADMIN_PASSWORD")
	if email == "" || username == "" || len(password) < 10 {
		log.Fatal("SEED_ADMIN_EMAIL, SEED_ADMIN_USERNAME, SEED_ADMIN_PASSWORD (>=10 char) wajib diisi")
	}
	salt := make([]byte, 16)
	_, _ = rand.Read(salt)
	hash := hex.EncodeToString(salt) + ":" + hex.EncodeToString(argon2.IDKey([]byte(password), salt, 2, 19456, 1, 32))
	var adminID string
	err = db.QueryRow(ctx, `INSERT INTO users (email, username, display_name, password_hash, role, is_verified)
		VALUES ($1,$2,'Super Admin nasibWNI',$3,'SUPER_ADMIN',true)
		ON CONFLICT (email) DO UPDATE SET role='SUPER_ADMIN', is_verified=true RETURNING id::text`, email, username, hash).Scan(&adminID)
	if err != nil {
		log.Fatalf("seed admin: %v", err)
	}

	for i, code := range []string{"TWK", "TIU", "TKP"} {
		_, _ = db.Exec(ctx, `INSERT INTO question_categories (code, name, position) VALUES ($1,$2,$3) ON CONFLICT (code) DO NOTHING`,
			code, map[string]string{"TWK": "Tes Wawasan Kebangsaan", "TIU": "Tes Intelegensia Umum", "TKP": "Tes Karakteristik Pribadi"}[code], i)
	}
	topicIDs := map[string]string{}
	pos := map[string]int{}
	for _, t := range topics {
		slug := strings.ToLower(strings.ReplaceAll(strings.ReplaceAll(t.name, " ", "-"), "/", "-"))
		var id string
		err := db.QueryRow(ctx, `INSERT INTO question_topics (category_id, name, slug, position)
			SELECT id, $2, $3, $4 FROM question_categories WHERE code::text=$1
			ON CONFLICT (slug) DO UPDATE SET name=EXCLUDED.name RETURNING id::text`, t.code, t.name, strings.ToLower(t.code)+"-"+slug, pos[t.code]).Scan(&id)
		if err == nil {
			topicIDs[t.code+"|"+t.name] = id
		}
		pos[t.code]++
	}

	weights, _ := json.Marshal(map[string]int{"A": 1, "B": 2, "C": 3, "D": 4, "E": 5})
	var profileID string
	err = db.QueryRow(ctx, `INSERT INTO scoring_profiles (name, regulation_ref, duration_minutes, twk_count, tiu_count, tkp_count,
		twk_points_per_correct, tiu_points_per_correct, tkp_weights, min_twk, min_tiu, min_tkp, min_total, effective_from, is_active, notes)
		VALUES ($1,$2,100,30,35,45,5,5,$3,65,80,166,311,'2026-01-01',true,$4)
		ON CONFLICT (name) DO UPDATE SET is_active=true RETURNING id::text`,
		"SKD CPNS 2026 — Formasi Umum (baseline, perlu verifikasi resmi)",
		"KepmenPANRB No. 674 Tahun 2026 (rujukan publik; verifikasi resmi belum selesai)",
		weights, "BASELINE RISET: komposisi soal, bobot TKP, dan min_total perlu konfirmasi dokumen resmi BKN/PANRB.").Scan(&profileID)
	if err != nil {
		log.Fatalf("seed scoring profile: %v", err)
	}

	count := 0
	for _, s := range samples {
		tid := topicIDs[s.code+"|"+s.topic]
		if tid == "" {
			continue
		}
		opts, _ := json.Marshal([]map[string]string{
			{"key": "A", "text": s.opts[0]}, {"key": "B", "text": s.opts[1]},
			{"key": "C", "text": s.opts[2]}, {"key": "D", "text": s.opts[3]},
			{"key": "E", "text": s.opts[4]},
		})
		var qid string
		err := db.QueryRow(ctx, `INSERT INTO questions (category_id, topic_id, difficulty, stem, options, correct_key, explanation,
			reference_note, status, created_by, reviewed_by)
			SELECT qc.id, $2, $3, $4, $5, $6, $7, 'SOAL CONTOH ORISINAL untuk uji fungsi', 'PUBLISHED', $8, $8
			FROM question_categories qc
			WHERE qc.code::text=$1 AND NOT EXISTS (SELECT 1 FROM questions WHERE stem=$4)
			RETURNING id::text`, s.code, tid, s.difficulty, s.stem, opts, s.correct, s.explanation, adminID).Scan(&qid)
		if err == nil {
			count++
		} else {
			// Perbaiki soal contoh lama (mis. opsi placeholder) agar sesuai sampel terkini.
			_, _ = db.Exec(ctx, `UPDATE questions SET options=$1, correct_key=$2, explanation=$3, difficulty=$4
				WHERE stem=$5 AND reference_note LIKE 'SOAL CONTOH%'`, opts, s.correct, s.explanation, s.difficulty, s.stem)
		}
	}

	var tryoutID string
	err = db.QueryRow(ctx, `INSERT INTO tryouts (title, description, scoring_profile_id, status, published_at, created_by)
		SELECT 'Tryout Contoh — Uji Fungsi','Paket contoh orisinal untuk menguji alur ujian & penilaian.', $1,'PUBLISHED',now(),$2
		WHERE NOT EXISTS (SELECT 1 FROM tryouts WHERE title='Tryout Contoh — Uji Fungsi') RETURNING id::text`, profileID, adminID).Scan(&tryoutID)
	if err != nil {
		_ = db.QueryRow(ctx, `SELECT id::text FROM tryouts WHERE title='Tryout Contoh — Uji Fungsi'`).Scan(&tryoutID)
	}
	if tryoutID != "" {
		qrows, _ := db.Query(ctx, `SELECT q.id::text, qc.code::text FROM questions q
			JOIN question_categories qc ON qc.id=q.category_id
			WHERE q.status='PUBLISHED' AND q.reference_note LIKE 'SOAL CONTOH%' ORDER BY q.created_at, q.id`)
		if qrows != nil {
			i := 0
			for qrows.Next() {
				var qid, code string
				if qrows.Scan(&qid, &code) == nil {
					i++
					_, _ = db.Exec(ctx, `INSERT INTO tryout_questions (tryout_id, question_id, section, position)
						VALUES ($1,$2,$3,$4) ON CONFLICT DO NOTHING`, tryoutID, qid, code, i)
				}
			}
			qrows.Close()
		}
	}

	log.Printf("Seed selesai: admin=%s, 3 kategori, %d materi, 1 profil penilaian, %d soal contoh baru, 1 tryout contoh.", email, len(topics), count)
	log.Println("PERINGATAN: verifikasi regulasi SKD resmi & ganti soal contoh sebelum peluncuran publik.")
}
