package words

import (
	"database/sql"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strings"

	"wordrec/common/timeutil"
)

// posPattern matches standard English part-of-speech markers followed by whitespace.
var posPattern = regexp.MustCompile(`(?i)\b(modal\s+verb|auxiliary\s+verb|aux\s+verb|indefinite\s+article|definite\s+article|n|v|vt|vi|adj|adv|conj|pron|prep|num|art|int|aux|abbr|det|article|verb|phrase|pref|suf)\.\s`)

type Service struct {
	db *sql.DB
}

func NewService(db *sql.DB) *Service {
	return &Service{db: db}
}

// ExtractPOS validates that trans contains a POS tag with trailing space (e.g. "n. ", "v. ", "abbr. ", "modal verb. ").
func ExtractPOS(trans string) (string, bool) {
	t := strings.TrimSpace(trans)
	m := posPattern.FindStringSubmatch(t)
	if len(m) < 2 {
		return "", false
	}
	tag := strings.Join(strings.Fields(strings.ToLower(m[1])), " ")
	switch tag {
	case "modal verb":
		tag = "modal v"
	case "auxiliary verb", "aux verb":
		tag = "aux"
	case "indefinite article", "definite article", "article":
		tag = "art"
	case "verb":
		tag = "v"
	}
	return tag + ".", true
}

func (s *Service) List(q WordListQuery) (WordListResult, error) {
	if q.Page < 1 {
		q.Page = 1
	}
	if q.PageSize < 1 || q.PageSize > 200 {
		q.PageSize = 30
	}

	where := []string{"1=1"}
	args := []any{}

	if kw := strings.TrimSpace(q.Query); kw != "" {
		like := "%" + kw + "%"
		where = append(where, "(w.word LIKE ? OR w.trans LIKE ?)")
		args = append(args, like, like)
	}
	if pos := strings.TrimSpace(strings.ToLower(q.POS)); pos != "" && pos != "all" {
		if !strings.HasSuffix(pos, ".") {
			pos += "."
		}
		where = append(where, "LOWER(w.pos) = ?")
		args = append(args, pos)
	}
	if src := strings.TrimSpace(q.Source); src != "" && src != "all" {
		where = append(where, "w.source = ?")
		args = append(args, src)
	}
	if diff := strings.TrimSpace(q.Difficulty); diff != "" && diff != "all" {
		where = append(where, "w.difficulty = ?")
		args = append(args, diff)
	}

	switch q.Filter {
	case "mistakes":
		where = append(where, "COALESCE(m.times, 0) > 0")
	case "clean":
		where = append(where, "COALESCE(m.times, 0) = 0")
	case "assigned":
		where = append(where, "a.wid IS NOT NULL")
	}

	if len(q.ExcludeStudiedBy) > 0 {
		placeholders := make([]string, 0, len(q.ExcludeStudiedBy))
		for _, uid := range q.ExcludeStudiedBy {
			if uid <= 0 {
				continue
			}
			placeholders = append(placeholders, "?")
			args = append(args, uid)
		}
		if len(placeholders) > 0 {
			where = append(where, fmt.Sprintf(
				"NOT EXISTS (SELECT 1 FROM word_memory wm WHERE wm.wid = w.id AND wm.uid IN (%s))",
				strings.Join(placeholders, ","),
			))
		}
	}

	whereSQL := strings.Join(where, " AND ")

	joinSQL := `
		LEFT JOIN mistake_book m ON m.wid = w.id AND m.uid = ?
		LEFT JOIN (
			SELECT DISTINCT aw.wid
			FROM assignment_words aw
			INNER JOIN assignments asn ON asn.id = aw.assignment_id
			WHERE asn.student_id = ?
		) a ON a.wid = w.id
	`
	baseArgs := []any{q.StudentUID, q.StudentUID}

	var total int
	countSQL := fmt.Sprintf("SELECT COUNT(1) FROM words w %s WHERE %s", joinSQL, whereSQL)
	if err := s.db.QueryRow(countSQL, append(baseArgs, args...)...).Scan(&total); err != nil {
		return WordListResult{}, err
	}

	orderSQL := "w.id ASC"
	switch q.Sort {
	case "id_desc":
		orderSQL = "w.id DESC"
	case "word_asc":
		orderSQL = "LOWER(w.word) ASC"
	case "mistakes_desc":
		orderSQL = "COALESCE(m.times, 0) DESC, w.id ASC"
	case "random":
		orderSQL = "RANDOM()"
	}

	offset := (q.Page - 1) * q.PageSize
	selectSQL := fmt.Sprintf(`
		SELECT w.id, w.word, w.trans, w.pos, w.source, w.difficulty, w.created_at, COALESCE(m.times, 0), CASE WHEN a.wid IS NOT NULL THEN 1 ELSE 0 END
		FROM words w
		%s
		WHERE %s
		ORDER BY %s
		LIMIT ? OFFSET ?
	`, joinSQL, whereSQL, orderSQL)

	queryArgs := append(append(baseArgs, args...), q.PageSize, offset)
	rows, err := s.db.Query(selectSQL, queryArgs...)
	if err != nil {
		return WordListResult{}, err
	}
	defer rows.Close()

	items := make([]Word, 0)
	for rows.Next() {
		var w Word
		var assigned int
		if err := rows.Scan(&w.ID, &w.Word, &w.Trans, &w.POS, &w.Source, &w.Difficulty, &w.CreatedAt, &w.MistakeTimes, &assigned); err != nil {
			return WordListResult{}, err
		}
		w.IsAssigned = assigned == 1
		items = append(items, w)
	}
	return WordListResult{
		Items:    items,
		Total:    total,
		Page:     q.Page,
		PageSize: q.PageSize,
	}, nil
}

// ListIDs returns all word IDs matching the given filter criteria (for batch select-all across pages).
func (s *Service) ListIDs(q WordListQuery) ([]int64, error) {
	where := []string{"1=1"}
	args := []any{}

	if kw := strings.TrimSpace(q.Query); kw != "" {
		like := "%" + kw + "%"
		where = append(where, "(w.word LIKE ? OR w.trans LIKE ?)")
		args = append(args, like, like)
	}
	if pos := strings.TrimSpace(strings.ToLower(q.POS)); pos != "" && pos != "all" {
		if !strings.HasSuffix(pos, ".") {
			pos += "."
		}
		where = append(where, "LOWER(w.pos) = ?")
		args = append(args, pos)
	}
	if src := strings.TrimSpace(q.Source); src != "" && src != "all" {
		where = append(where, "w.source = ?")
		args = append(args, src)
	}
	if diff := strings.TrimSpace(q.Difficulty); diff != "" && diff != "all" {
		where = append(where, "w.difficulty = ?")
		args = append(args, diff)
	}

	sqlStr := fmt.Sprintf("SELECT w.id FROM words w WHERE %s ORDER BY w.id ASC LIMIT 50000", strings.Join(where, " AND "))
	rows, err := s.db.Query(sqlStr, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	ids := make([]int64, 0)
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err == nil {
			ids = append(ids, id)
		}
	}
	return ids, nil
}

func (s *Service) ListPOS() ([]string, error) {
	rows, err := s.db.Query(`SELECT DISTINCT pos FROM words WHERE pos != '' ORDER BY pos ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]string, 0)
	for rows.Next() {
		var p string
		if err := rows.Scan(&p); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, nil
}

func (s *Service) ImportCSV(content, mode string) (ImportResult, error) {
	cleaned := strings.TrimPrefix(content, "\ufeff")
	cleaned = strings.ReplaceAll(cleaned, "\r\n", "\n")

	reader := csv.NewReader(strings.NewReader(cleaned))
	reader.FieldsPerRecord = -1
	reader.TrimLeadingSpace = true

	entries := make(map[string]string)
	rejected := make([]ImportRejectedItem, 0)

	rowIdx := 0
	for {
		record, err := reader.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			rejected = append(rejected, ImportRejectedItem{
				Word:   fmt.Sprintf("第 %d 行", rowIdx+1),
				Trans:  "",
				Reason: "CSV 解析错误：" + err.Error(),
			})
			rowIdx++
			continue
		}
		if len(record) == 0 || (len(record) == 1 && strings.TrimSpace(record[0]) == "") {
			rowIdx++
			continue
		}
		if len(record) < 2 {
			rejected = append(rejected, ImportRejectedItem{
				Word:   strings.TrimSpace(record[0]),
				Trans:  "",
				Reason: "格式错误：CSV 每行需要包含 word,trans 两列",
			})
			rowIdx++
			continue
		}
		w := strings.TrimSpace(record[0])
		tr := strings.TrimSpace(strings.Join(record[1:], ", "))
		if rowIdx == 0 && strings.EqualFold(w, "word") && strings.EqualFold(tr, "trans") {
			rowIdx++
			continue
		}
		entries[w] = tr
		rowIdx++
	}

	res, err := s.importEntries(entries, mode)
	if err != nil {
		return ImportResult{}, err
	}
	res.Rejected = append(rejected, res.Rejected...)
	return res, nil
}

func (s *Service) ImportRawJSON(data []byte, mode string) (ImportResult, error) {
	// Support both {"word": "trans"} directly and {"entries": {"word": "trans"}, "mode": "..."}.
	var wrapped ImportJSONRequest
	if err := json.Unmarshal(data, &wrapped); err == nil && len(wrapped.Entries) > 0 {
		if wrapped.Mode != "" {
			mode = wrapped.Mode
		}
		return s.importEntries(wrapped.Entries, mode)
	}

	var direct map[string]string
	if err := json.Unmarshal(data, &direct); err != nil {
		return ImportResult{}, errors.New("JSON 格式错误，需要 {\"word\": \"n. 释义\"} 对象")
	}
	return s.importEntries(direct, mode)
}

func (s *Service) importEntries(entries map[string]string, mode string) (ImportResult, error) {
	res := ImportResult{Rejected: make([]ImportRejectedItem, 0)}
	overwrite := strings.EqualFold(strings.TrimSpace(mode), "overwrite")
	now := timeutil.NowUTC()

	tx, err := s.db.Begin()
	if err != nil {
		return ImportResult{}, err
	}
	defer tx.Rollback()

	existingMap := make(map[string]int64, 1024)
	erows, err := tx.Query(`SELECT id, LOWER(word) FROM words`)
	if err != nil {
		return ImportResult{}, err
	}
	for erows.Next() {
		var id int64
		var lw string
		if err := erows.Scan(&id, &lw); err == nil {
			existingMap[lw] = id
		}
	}
	_ = erows.Close()

	insertStmt, err := tx.Prepare(`INSERT INTO words(word, trans, pos, source, difficulty, created_at) VALUES (?, ?, ?, ?, ?, ?)`)
	if err != nil {
		return ImportResult{}, err
	}
	defer insertStmt.Close()

	updateStmt, err := tx.Prepare(`UPDATE words SET trans = ?, pos = ?, source = CASE WHEN source = '' THEN '手动导入' ELSE source END, difficulty = CASE WHEN difficulty = '' THEN ? ELSE difficulty END WHERE id = ?`)
	if err != nil {
		return ImportResult{}, err
	}
	defer updateStmt.Close()

	for rawWord, rawTrans := range entries {
		w := strings.TrimSpace(rawWord)
		tr := strings.TrimSpace(rawTrans)
		if w == "" {
			res.Rejected = append(res.Rejected, ImportRejectedItem{Word: w, Trans: tr, Reason: "单词不能为空"})
			continue
		}
		pos, ok := ExtractPOS(tr)
		if !ok {
			res.Rejected = append(res.Rejected, ImportRejectedItem{
				Word:   w,
				Trans:  tr,
				Reason: "释义必须包含词性标注（如 n. / v. / adj. / adv. / conj. / pron. / prep. ）",
			})
			continue
		}

		lw := strings.ToLower(w)
		diff := InferDifficulty(w, pos, "手动导入")
		if existingID, found := existingMap[lw]; found {
			if overwrite {
				if _, err := updateStmt.Exec(tr, pos, diff, existingID); err != nil {
					return ImportResult{}, err
				}
				res.Updated++
			}
			continue
		}
		insRes, err := insertStmt.Exec(w, tr, pos, "手动导入", diff, now)
		if err != nil {
			return ImportResult{}, err
		}
		newID, _ := insRes.LastInsertId()
		existingMap[lw] = newID
		res.Inserted++
	}

	if err := tx.Commit(); err != nil {
		return ImportResult{}, err
	}
	return res, nil
}

func (s *Service) importCSVWithMeta(content, mode, source, difficulty string, limit int) (ImportResult, error) {
	r := csv.NewReader(strings.NewReader(strings.TrimPrefix(content, "\uFEFF")))
	r.FieldsPerRecord = -1
	r.TrimLeadingSpace = true

	entries := make(map[string]string)
	rowIdx := 0
	for {
		rec, err := r.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return ImportResult{}, fmt.Errorf("CSV 解析失败: %w", err)
		}
		rowIdx++
		if len(rec) < 2 {
			continue
		}
		w := strings.TrimSpace(rec[0])
		tr := strings.TrimSpace(strings.Join(rec[1:], ","))
		if rowIdx == 1 && (strings.EqualFold(w, "word") || strings.EqualFold(w, "单词")) {
			continue
		}
		if w == "" {
			continue
		}
		entries[w] = tr
		if limit > 0 && len(entries) >= limit {
			break
		}
	}
	return s.importEntriesWithMeta(entries, mode, source, difficulty)
}

func (s *Service) CreateWord(req UpsertWordRequest) (Word, error) {
	w := strings.TrimSpace(req.Word)
	tr := strings.TrimSpace(req.Trans)
	if w == "" {
		return Word{}, errors.New("单词不能为空")
	}
	pos, ok := ExtractPOS(tr)
	if !ok {
		return Word{}, errors.New("释义必须包含带空格的词性标注（如 n. / v. / adj. / modal v. ）")
	}
	src := strings.TrimSpace(req.Source)
	if src == "" {
		src = "手动添加"
	}
	diff := strings.TrimSpace(req.Difficulty)
	if diff == "" {
		diff = InferDifficulty(w, pos, src)
	}
	var exists int
	if err := s.db.QueryRow(`SELECT COUNT(1) FROM words WHERE LOWER(word) = LOWER(?)`, w).Scan(&exists); err != nil {
		return Word{}, err
	}
	if exists > 0 {
		return Word{}, errors.New("该单词已存在")
	}
	now := timeutil.NowUTC()
	res, err := s.db.Exec(
		`INSERT INTO words(word, trans, pos, source, difficulty, created_at) VALUES (?, ?, ?, ?, ?, ?)`,
		w, tr, pos, src, diff, now,
	)
	if err != nil {
		return Word{}, err
	}
	id, _ := res.LastInsertId()
	return Word{
		ID:         id,
		Word:       w,
		Trans:      tr,
		POS:        pos,
		Source:     src,
		Difficulty: diff,
		CreatedAt:  now,
	}, nil
}

func (s *Service) UpdateWord(id int64, req UpsertWordRequest) (Word, error) {
	w := strings.TrimSpace(req.Word)
	tr := strings.TrimSpace(req.Trans)
	if w == "" {
		return Word{}, errors.New("单词不能为空")
	}
	pos, ok := ExtractPOS(tr)
	if !ok {
		return Word{}, errors.New("释义必须包含带空格的词性标注（如 n. / v. / adj. / modal v. ）")
	}
	src := strings.TrimSpace(req.Source)
	diff := strings.TrimSpace(req.Difficulty)
	if diff == "" {
		diff = InferDifficulty(w, pos, src)
	}
	var dup int
	if err := s.db.QueryRow(`SELECT COUNT(1) FROM words WHERE LOWER(word) = LOWER(?) AND id != ?`, w, id).Scan(&dup); err != nil {
		return Word{}, err
	}
	if dup > 0 {
		return Word{}, errors.New("已存在同名的其他单词")
	}
	res, err := s.db.Exec(
		`UPDATE words SET word = ?, trans = ?, pos = ?, source = ?, difficulty = ? WHERE id = ?`,
		w, tr, pos, src, diff, id,
	)
	if err != nil {
		return Word{}, err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return Word{}, errors.New("单词不存在")
	}
	var out Word
	if err := s.db.QueryRow(
		`SELECT id, word, trans, pos, source, difficulty, created_at FROM words WHERE id = ?`, id,
	).Scan(&out.ID, &out.Word, &out.Trans, &out.POS, &out.Source, &out.Difficulty, &out.CreatedAt); err != nil {
		return Word{}, err
	}
	return out, nil
}

func (s *Service) DeleteWord(id int64) error {
	res, err := s.db.Exec(`DELETE FROM words WHERE id = ?`, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return errors.New("单词不存在")
	}
	return nil
}

func (s *Service) BatchDeleteWords(ids []int64) (int64, error) {
	unique := make([]int64, 0, len(ids))
	seen := make(map[int64]struct{}, len(ids))
	for _, id := range ids {
		if id <= 0 {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		unique = append(unique, id)
	}
	if len(unique) == 0 {
		return 0, errors.New("请先选择要删除的单词")
	}

	tx, err := s.db.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	const chunkSize = 500
	var totalAffected int64
	for start := 0; start < len(unique); start += chunkSize {
		end := start + chunkSize
		if end > len(unique) {
			end = len(unique)
		}
		chunk := unique[start:end]
		placeholders := make([]string, len(chunk))
		args := make([]any, len(chunk))
		for i, id := range chunk {
			placeholders[i] = "?"
			args[i] = id
		}
		q := fmt.Sprintf(`DELETE FROM words WHERE id IN (%s)`, strings.Join(placeholders, ","))
		res, err := tx.Exec(q, args...)
		if err != nil {
			return 0, err
		}
		n, _ := res.RowsAffected()
		totalAffected += n
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return totalAffected, nil
}

func (s *Service) BatchUpdateWords(req BatchUpdateWordsRequest) (int64, error) {
	sets := make([]string, 0, 2)
	setArgs := make([]any, 0, 2)
	if req.Source != nil {
		if src := strings.TrimSpace(*req.Source); src != "" {
			sets = append(sets, "source = ?")
			setArgs = append(setArgs, src)
		}
	}
	if req.Difficulty != nil {
		if diff := strings.TrimSpace(*req.Difficulty); diff != "" {
			sets = append(sets, "difficulty = ?")
			setArgs = append(setArgs, diff)
		}
	}
	if len(sets) == 0 {
		return 0, errors.New("请至少填写要修改的来源或难度")
	}

	unique := make([]int64, 0, len(req.IDs))
	seen := make(map[int64]struct{}, len(req.IDs))
	for _, id := range req.IDs {
		if id <= 0 {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		unique = append(unique, id)
	}
	if len(unique) == 0 {
		return 0, errors.New("请先选择要修改的单词")
	}

	tx, err := s.db.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	const chunkSize = 500
	var totalAffected int64
	for start := 0; start < len(unique); start += chunkSize {
		end := start + chunkSize
		if end > len(unique) {
			end = len(unique)
		}
		chunk := unique[start:end]
		placeholders := make([]string, len(chunk))
		args := make([]any, 0, len(setArgs)+len(chunk))
		args = append(args, setArgs...)
		for i, id := range chunk {
			placeholders[i] = "?"
			args = append(args, id)
		}
		q := fmt.Sprintf(`UPDATE words SET %s WHERE id IN (%s)`, strings.Join(sets, ", "), strings.Join(placeholders, ","))
		res, err := tx.Exec(q, args...)
		if err != nil {
			return 0, err
		}
		n, _ := res.RowsAffected()
		totalAffected += n
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return totalAffected, nil
}
