package question

import (
	"fmt"
	"math/rand"
	"strconv"
	"strings"
	"time"
)

type Generated struct {
	CategoryCode string              `json:"categoryCode"`
	TopicSlug    string              `json:"topicSlug"`
	Difficulty   string              `json:"difficulty"`
	Stem         string              `json:"stem"`
	Options      []map[string]string `json:"options"`
	CorrectKey   string              `json:"correctKey"`
	Explanation  string              `json:"explanation"`
}

var keys = []string{"A", "B", "C", "D", "E"}

func makeOptions(rng *rand.Rand, correct int, distractors []int) ([]map[string]string, string) {
	seen := map[int]bool{correct: true}
	opts := []int{correct}
	for _, d := range distractors {
		val := d
		for seen[val] {
			val += rng.Intn(7) + 1
		}
		seen[val] = true
		opts = append(opts, val)
	}
	for len(opts) < 5 {
		val := correct + len(opts)*3 + rng.Intn(5) + 1
		for seen[val] {
			val++
		}
		seen[val] = true
		opts = append(opts, val)
	}
	rng.Shuffle(len(opts), func(i, j int) { opts[i], opts[j] = opts[j], opts[i] })
	out := []map[string]string{}
	correctKey := "A"
	for i, v := range opts {
		out = append(out, map[string]string{"key": keys[i], "text": strconv.Itoa(v)})
		if v == correct {
			correctKey = keys[i]
		}
	}
	return out, correctKey
}

// GenerateTIU menghasilkan soal TIU ORISINAL dari pola matematika/logika — bukan salinan bank soal lain.
func GenerateTIU(count int, seed int64) []Generated {
	if seed == 0 {
		seed = time.Now().UnixNano()
	}
	rng := rand.New(rand.NewSource(seed))
	out := make([]Generated, 0, count)
	seenStem := map[string]bool{}

	for len(out) < count {
		switch rng.Intn(5) {
		case 0: // Deret aritmetika / selisih bertambah
			start := rng.Intn(12) + 2
			step := rng.Intn(6) + 2
			inc := rng.Intn(4) + 1
			seq := []int{start}
			cur, delta := start, step
			for i := 1; i < 5; i++ {
				cur += delta
				seq = append(seq, cur)
				delta += inc
			}
			ans := cur + delta
			opts, key := makeOptions(rng, ans, []int{ans - inc, ans + inc, ans + step, ans - step})
			out = append(out, Generated{
				CategoryCode: "TIU", TopicSlug: "tiu-deret-angka", Difficulty: "SEDANG",
				Stem: "Lanjutkan pola deret berikut: " + intsToText(seq) + ", ...",
				Options: opts, CorrectKey: key,
				Explanation: fmt.Sprintf("Selisih antarsuku bertambah %d setiap langkah (%d, %d, %d, %d), sehingga suku berikutnya = %d + %d = %d.",
					inc, step, step+inc, step+2*inc, step+3*inc, cur, delta, ans),
			})
		case 1: // Diskon & harga
			price := (rng.Intn(20) + 5) * 1000
			disc := (rng.Intn(4) + 1) * 5
			ans := price * (100 - disc) / 100
			opts, key := makeOptions(rng, ans, []int{price * disc / 100, price - disc, ans + 5000, ans - 5000})
			out = append(out, Generated{
				CategoryCode: "TIU", TopicSlug: "tiu-perbandingan-kuantitatif", Difficulty: "MUDAH",
				Stem: fmt.Sprintf("Sebuah buku berharga Rp%s mendapat diskon %d%%. Berapa harga setelah diskon?", formatRp(price), disc),
				Options: opts, CorrectKey: key,
				Explanation: fmt.Sprintf("Diskon = %d%% × Rp%s = Rp%s; harga akhir = Rp%s − Rp%s = Rp%s.",
					disc, formatRp(price), formatRp(price*disc/100), formatRp(price), formatRp(price*disc/100), formatRp(ans)),
			})
		case 2: // Kecepatan / laju
			rate := rng.Intn(8) + 3
			mins := (rng.Intn(6) + 2) * 10
			ans := rate * mins / 60
			if ans*60 != rate*mins {
				continue
			}
			opts, key := makeOptions(rng, ans, []int{rate + mins, ans + rate, ans * 2, ans - 1})
			out = append(out, Generated{
				CategoryCode: "TIU", TopicSlug: "tiu-soal-cerita", Difficulty: "SEDANG",
				Stem: fmt.Sprintf("Andi menyelesaikan %d soal per jam. Jika belajar selama %d menit dengan ritme sama, berapa soal yang selesai?", rate, mins),
				Options: opts, CorrectKey: key,
				Explanation: fmt.Sprintf("%d menit = %d/60 jam; %d × %d/60 = %d soal.", mins, mins, rate, mins, ans),
			})
		case 3: // Analogi verbal (pasangan terkurasi orisinal)
			pairs := [][4]string{
				{"BUKU", "BACA", "LAGU", "DENGAR"},
				{"PENA", "TULIS", "GUNTING", "POTONG"},
				{"KUNCI", "BUKA", "GEMBOK", "TUTUP"},
				{"CERMIN", "LIHAT", "TELINGA", "DENGAR"},
				{"KOMPOR", "MASAK", "TEMPAT TIDUR", "TIDUR"},
				{"SEPATU", "JALAN", "SARUNG TANGAN", "MENGGENGAM"},
				{"SENDOK", "MAKAN", "KUAS", "MELUKIS"},
				{"JAM", "WAKTU", "TIMBANGAN", "BERAT"},
				{"TERMOMETER", "SUHU", "PENGARIS", "PANJANG"},
				{"KAMERA", "FOTO", "MIKROFON", "REKAM SUARA"},
			}
			p := pairs[rng.Intn(len(pairs))]
			pool := []string{p[3], p[0], p[1], p[2], "BERJALAN", "MENULIS", "MEMBACA", "BERENANG"}
			rng.Shuffle(len(pool), func(i, j int) { pool[i], pool[j] = pool[j], pool[i] })
			all := []string{p[3]}
			seenText := map[string]bool{strings.ToUpper(p[3]): true}
			for _, w := range pool {
				uw := strings.ToUpper(w)
				if !seenText[uw] {
					seenText[uw] = true
					all = append(all, w)
				}
				if len(all) == 5 {
					break
				}
			}
			rng.Shuffle(len(all), func(i, j int) { all[i], all[j] = all[j], all[i] })
			opts := []map[string]string{}
			correctKey := "A"
			for i, text := range all {
				opts = append(opts, map[string]string{"key": keys[i], "text": strings.Title(strings.ToLower(text))})
				if strings.EqualFold(text, p[3]) {
					correctKey = keys[i]
				}
			}
			out = append(out, Generated{
				CategoryCode: "TIU", TopicSlug: "tiu-penalaran-analogi", Difficulty: "MUDAH",
				Stem: fmt.Sprintf("%s : %s = %s : ...", p[0], p[1], p[2]),
				Options: opts, CorrectKey: correctKey,
				Explanation: fmt.Sprintf("%s digunakan untuk %s; demikian pula %s digunakan untuk %s.", p[0], strings.ToLower(p[1]), p[2], strings.ToLower(p[3])),
			})
		case 4: // Analogi angka (perkalian)
			a := rng.Intn(9) + 2
			mul := rng.Intn(5) + 2
			b := rng.Intn(9) + 2
			ans := b * mul
			opts, key := makeOptions(rng, ans, []int{b + mul, ans + mul, ans - b, b * (mul + 1)})
			out = append(out, Generated{
				CategoryCode: "TIU", TopicSlug: "tiu-penalaran-analogi", Difficulty: "MUDAH",
				Stem: fmt.Sprintf("%d : %d = %d : ...", a, a*mul, b),
				Options: opts, CorrectKey: key,
				Explanation: fmt.Sprintf("Aturan: bilangan pertama dikali %d; %d × %d = %d.", mul, b, mul, ans),
			})
		}
		if len(out) > 0 {
			last := out[len(out)-1]
			if seenStem[last.Stem] {
				out = out[:len(out)-1]
				continue
			}
			seenStem[last.Stem] = true
		}
	}
	return out
}

func intsToText(xs []int) string {
	parts := make([]string, len(xs))
	for i, x := range xs {
		parts[i] = strconv.Itoa(x)
	}
	return strings.Join(parts, ", ")
}

func formatRp(n int) string {
	s := strconv.Itoa(n)
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte('.')
		}
		b.WriteByte(s[i])
	}
	return b.String()
}
