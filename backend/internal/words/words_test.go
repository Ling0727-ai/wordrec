package words

import (
	"database/sql"
	"testing"

	_ "modernc.org/sqlite"
)

func TestExtractPOS(t *testing.T) {
	valid := []struct {
		in  string
		pos string
	}{
		{"n. 苹果", "n."},
		{"v. 放弃；抛弃", "v."},
		{"adj. 准确的 n. 准确", "adj."},
		{"prep. 尽管", "prep."},
		{"conj. 虽然", "conj."},
		{"pron. 他", "pron."},
		{"adv. 清晰地", "adv."},
		{"abbr. 光盘", "abbr."},
		{"indefinite article. 一（个）", "art."},
		{"modal verb. 应当，应该", "modal v."},
		{"auxiliary verb. 助动词", "aux."},
		{"det. 一些", "det."},
	}
	for _, tc := range valid {
		got, ok := ExtractPOS(tc.in)
		if !ok || got != tc.pos {
			t.Fatalf("ExtractPOS(%q) = (%q, %v), want (%q, true)", tc.in, got, ok, tc.pos)
		}
	}

	invalid := []string{
		"苹果",
		"n.苹果",
		"名词 苹果",
		"",
	}
	for _, in := range invalid {
		if got, ok := ExtractPOS(in); ok {
			t.Fatalf("ExtractPOS(%q) = (%q, true), want rejected", in, got)
		}
	}
}

func TestImportCSV(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	defer db.Close()

	_, err = db.Exec(`
		CREATE TABLE words (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			word TEXT NOT NULL UNIQUE,
			trans TEXT NOT NULL,
			pos TEXT NOT NULL DEFAULT '',
			source TEXT NOT NULL DEFAULT '',
			difficulty TEXT NOT NULL DEFAULT '',
			created_at TEXT NOT NULL
		);
	`)
	if err != nil {
		t.Fatalf("create table: %v", err)
	}

	svc := NewService(db)
	csvInput := "\ufeffword,trans\n" +
		"apple,n. 苹果\n" +
		"run,\"v. 跑, 奔跑\"\n" +
		"badword,没有词性的释义\n" +
		"brokenline\n"

	res, err := svc.ImportCSV(csvInput, "skip")
	if err != nil {
		t.Fatalf("ImportCSV failed: %v", err)
	}
	if res.Inserted != 2 {
		t.Fatalf("expected 2 inserted, got %d (rejected=%+v)", res.Inserted, res.Rejected)
	}
	if len(res.Rejected) != 2 {
		t.Fatalf("expected 2 rejected, got %d (%+v)", len(res.Rejected), res.Rejected)
	}
}

func TestInferSourceAndDifficulty(t *testing.T) {
	if got := InferSourceFromURL("https://example.com/3-CET4-order.json"); got != "CET-4" {
		t.Fatalf("expected CET-4, got %s", got)
	}
	if got := InferSourceFromURL("https://example.com/toefl.json"); got != "TOEFL" {
		t.Fatalf("expected TOEFL, got %s", got)
	}
	if got := InferDifficulty("abandon", "v.", "CET-4"); got != DiffMedium {
		t.Fatalf("expected %s, got %s", DiffMedium, got)
	}
	if got := InferDifficulty("ephemeral", "adj.", "SAT"); got != DiffExpert {
		t.Fatalf("expected %s, got %s", DiffExpert, got)
	}
	if got := InferDifficulty("cat", "n.", "网络导入"); got != DiffEasy {
		t.Fatalf("expected %s, got %s", DiffEasy, got)
	}
}
