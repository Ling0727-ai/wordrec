package words

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
	"unicode"

	"wordrec/common/timeutil"
)

const (
	DiffEasy   = "简单"
	DiffMedium = "中等"
	DiffHard   = "较难"
	DiffExpert = "困难"
)

// WordBankPresets lists verified open-source English vocabulary JSON sources from KyleBing/english-vocabulary.
var WordBankPresets = []WordBankPreset{
	{
		Key:        "junior",
		Name:       "初中核心词汇",
		Source:     "初中",
		Difficulty: DiffEasy,
		URL:        "https://raw.githubusercontent.com/KyleBing/english-vocabulary/master/json/1-%E5%88%9D%E4%B8%AD-%E9%A1%BA%E5%BA%8F.json",
	},
	{
		Key:        "senior",
		Name:       "高中核心词汇",
		Source:     "高中",
		Difficulty: DiffMedium,
		URL:        "https://raw.githubusercontent.com/KyleBing/english-vocabulary/master/json/2-%E9%AB%98%E4%B8%AD-%E9%A1%BA%E5%BA%8F.json",
	},
	{
		Key:        "cet4",
		Name:       "大学英语四级 (CET-4)",
		Source:     "CET-4",
		Difficulty: DiffMedium,
		URL:        "https://raw.githubusercontent.com/KyleBing/english-vocabulary/master/json/3-CET4-%E9%A1%BA%E5%BA%8F.json",
	},
	{
		Key:        "cet6",
		Name:       "大学英语六级 (CET-6)",
		Source:     "CET-6",
		Difficulty: DiffHard,
		URL:        "https://raw.githubusercontent.com/KyleBing/english-vocabulary/master/json/4-CET6-%E9%A1%BA%E5%BA%8F.json",
	},
	{
		Key:        "kaoyan",
		Name:       "考研英语词汇",
		Source:     "考研",
		Difficulty: DiffHard,
		URL:        "https://raw.githubusercontent.com/KyleBing/english-vocabulary/master/json/5-%E8%80%83%E7%A0%94-%E9%A1%BA%E5%BA%8F.json",
	},
	{
		Key:        "toefl",
		Name:       "托福词汇 (TOEFL)",
		Source:     "TOEFL",
		Difficulty: DiffHard,
		URL:        "https://raw.githubusercontent.com/KyleBing/english-vocabulary/master/json/6-%E6%89%98%E7%A6%8F-%E9%A1%BA%E5%BA%8F.json",
	},
	{
		Key:        "sat",
		Name:       "SAT 学术词汇",
		Source:     "SAT",
		Difficulty: DiffExpert,
		URL:        "https://raw.githubusercontent.com/KyleBing/english-vocabulary/master/json/7-SAT-%E9%A1%BA%E5%BA%8F.json",
	},
}

// InferSourceFromURL detects a friendly source tag from a remote URL or filename.
func InferSourceFromURL(rawURL string) string {
	lower := strings.ToLower(rawURL)
	switch {
	case strings.Contains(lower, "cet4") || strings.Contains(lower, "cet-4"):
		return "CET-4"
	case strings.Contains(lower, "cet6") || strings.Contains(lower, "cet-6"):
		return "CET-6"
	case strings.Contains(lower, "toefl") || strings.Contains(rawURL, "托福"):
		return "TOEFL"
	case strings.Contains(lower, "ielts") || strings.Contains(rawURL, "雅思"):
		return "IELTS"
	case strings.Contains(lower, "gre"):
		return "GRE"
	case strings.Contains(lower, "sat"):
		return "SAT"
	case strings.Contains(lower, "kaoyan") || strings.Contains(rawURL, "考研"):
		return "考研"
	case strings.Contains(lower, "zhongkao") || strings.Contains(rawURL, "初中") || strings.Contains(rawURL, "中考"):
		return "初中"
	case strings.Contains(lower, "gaokao") || strings.Contains(rawURL, "高中") || strings.Contains(rawURL, "高考"):
		return "高中"
	default:
		return "网络导入"
	}
}

// InferDifficulty estimates a word's difficulty tag using its source and lexical complexity heuristics.
func InferDifficulty(word, pos, source string) string {
	srcLower := strings.ToLower(strings.TrimSpace(source))
	switch {
	case strings.Contains(srcLower, "gre") || strings.Contains(srcLower, "sat"):
		return DiffExpert
	case strings.Contains(srcLower, "cet-6") || strings.Contains(srcLower, "cet6") ||
		strings.Contains(srcLower, "考研") || strings.Contains(srcLower, "toefl") ||
		strings.Contains(srcLower, "ielts") || strings.Contains(srcLower, "托福") || strings.Contains(srcLower, "雅思"):
		return DiffHard
	case strings.Contains(srcLower, "cet-4") || strings.Contains(srcLower, "cet4") ||
		strings.Contains(srcLower, "高中") || strings.Contains(srcLower, "高考"):
		return DiffMedium
	case strings.Contains(srcLower, "小学") || strings.Contains(srcLower, "初中") || strings.Contains(srcLower, "中考"):
		return DiffEasy
	}

	// Lexical heuristic when source is unknown / generic.
	w := strings.ToLower(strings.TrimSpace(word))
	length := len(w)
	syllables := countApproxSyllables(w)

	score := 0
	if length >= 11 {
		score += 3
	} else if length >= 8 {
		score += 2
	} else if length >= 6 {
		score += 1
	}

	if syllables >= 4 {
		score += 2
	} else if syllables == 3 {
		score += 1
	}

	advancedSuffixes := []string{"tion", "sion", "ity", "ous", "ious", "eous", "ive", "ence", "ance", "ize", "ise", "ment", "able", "ible"}
	for _, suf := range advancedSuffixes {
		if strings.HasSuffix(w, suf) {
			score++
			break
		}
	}
	if pos == "adv." || pos == "conj." {
		score++
	}

	switch {
	case score >= 5:
		return DiffExpert
	case score >= 3:
		return DiffHard
	case score >= 2:
		return DiffMedium
	default:
		return DiffEasy
	}
}

func countApproxSyllables(w string) int {
	vowels := "aeiouy"
	groups := 0
	inVowel := false
	for _, r := range w {
		if !unicode.IsLetter(r) {
			continue
		}
		isV := strings.ContainsRune(vowels, unicode.ToLower(r))
		if isV && !inVowel {
			groups++
		}
		inVowel = isV
	}
	if groups == 0 {
		return 1
	}
	return groups
}

// kyleBingEntry matches KyleBing/english-vocabulary JSON items.
type kyleBingEntry struct {
	Word         string `json:"word"`
	Translations []struct {
		Translation string `json:"translation"`
		Type        string `json:"type"`
	} `json:"translations"`
}

func parseRemoteWordBank(raw []byte, formatHint string) (map[string]string, error) {
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" {
		return nil, fmt.Errorf("远端词库内容为空")
	}

	// 1. Array of structured entries (e.g. KyleBing/english-vocabulary JSON)
	if strings.HasPrefix(trimmed, "[") {
		var list []kyleBingEntry
		if err := json.Unmarshal(raw, &list); err == nil && len(list) > 0 && list[0].Word != "" {
			out := make(map[string]string, len(list))
			for _, it := range list {
				w := strings.TrimSpace(it.Word)
				if w == "" || len(it.Translations) == 0 {
					continue
				}
				parts := make([]string, 0, len(it.Translations))
				for _, tr := range it.Translations {
					t := strings.TrimSpace(tr.Translation)
					if t == "" {
						continue
					}
					typ := strings.TrimSpace(strings.TrimSuffix(tr.Type, "."))
					if typ != "" {
						parts = append(parts, fmt.Sprintf("%s. %s", strings.ToLower(typ), t))
					} else {
						parts = append(parts, t)
					}
				}
				if len(parts) > 0 {
					out[w] = strings.Join(parts, "；")
				}
			}
			if len(out) > 0 {
				return out, nil
			}
		}
		return nil, fmt.Errorf("无法识别 JSON 数组词库格式")
	}

	// 2. Simple JSON object {"word": "n. 释义"}
	if strings.HasPrefix(trimmed, "{") || formatHint == "json" {
		var obj map[string]string
		if err := json.Unmarshal(raw, &obj); err != nil {
			return nil, fmt.Errorf("JSON 格式解析失败: %w", err)
		}
		return obj, nil
	}

	// 3. Fallback: CSV ("word,trans")
	return nil, nil
}

// PullWordBank fetches a remote word bank (preset or custom URL), infers source & difficulty tags, and upserts into DB.
func (s *Service) PullWordBank(req PullWordBankRequest) (ImportResult, error) {
	targetURL := strings.TrimSpace(req.URL)
	source := strings.TrimSpace(req.Source)
	difficulty := strings.TrimSpace(req.Difficulty)

	if req.PresetKey != "" {
		found := false
		for _, p := range WordBankPresets {
			if p.Key == req.PresetKey {
				targetURL = p.URL
				if source == "" {
					source = p.Source
				}
				if difficulty == "" {
					difficulty = p.Difficulty
				}
				found = true
				break
			}
		}
		if !found {
			return ImportResult{}, fmt.Errorf("未知的预设词库: %s", req.PresetKey)
		}
	}

	if !strings.HasPrefix(targetURL, "http://") && !strings.HasPrefix(targetURL, "https://") {
		return ImportResult{}, fmt.Errorf("词库 URL 必须以 http:// 或 https:// 开头")
	}
	if source == "" {
		source = InferSourceFromURL(targetURL)
	}

	limit := req.Limit
	if limit <= 0 {
		limit = 50000
	} else if limit > 50000 {
		limit = 50000
	}

	client := &http.Client{Timeout: 25 * time.Second}
	resp, err := client.Get(targetURL)
	if err != nil {
		return ImportResult{}, fmt.Errorf("拉取网络词库失败: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return ImportResult{}, fmt.Errorf("远端返回错误状态码: %d", resp.StatusCode)
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 50<<20))
	if err != nil {
		return ImportResult{}, fmt.Errorf("读取远端词库失败: %w", err)
	}

	entries, err := parseRemoteWordBank(raw, "")
	if err != nil {
		return ImportResult{}, err
	}
	if entries == nil {
		// Try CSV fallback directly
		return s.importCSVWithMeta(string(raw), req.Mode, source, difficulty, limit)
	}

	trimmed := make(map[string]string, limit)
	count := 0
	for k, v := range entries {
		if count >= limit {
			break
		}
		trimmed[k] = v
		count++
	}
	return s.importEntriesWithMeta(trimmed, req.Mode, source, difficulty)
}

// AutoTagMissingWords fills missing source and difficulty tags for existing words in the DB.
func (s *Service) AutoTagMissingWords() (AutoTagResult, error) {
	rows, err := s.db.Query(`
		SELECT id, word, pos, source, difficulty
		FROM words
		WHERE source = '' OR difficulty = ''
	`)
	if err != nil {
		return AutoTagResult{}, err
	}
	type rowItem struct {
		id         int64
		word, pos  string
		src, diff  string
	}
	items := make([]rowItem, 0)
	for rows.Next() {
		var it rowItem
		if err := rows.Scan(&it.id, &it.word, &it.pos, &it.src, &it.diff); err == nil {
			items = append(items, it)
		}
	}
	_ = rows.Close()

	updated := 0
	tx, err := s.db.Begin()
	if err != nil {
		return AutoTagResult{}, err
	}
	defer tx.Rollback()

	for _, it := range items {
		newSrc := it.src
		if newSrc == "" {
			newSrc = "内置词库"
		}
		newDiff := it.diff
		if newDiff == "" {
			newDiff = InferDifficulty(it.word, it.pos, newSrc)
		}
		if _, err := tx.Exec(`UPDATE words SET source = ?, difficulty = ? WHERE id = ?`, newSrc, newDiff, it.id); err != nil {
			return AutoTagResult{}, err
		}
		updated++
	}
	if err := tx.Commit(); err != nil {
		return AutoTagResult{}, err
	}
	return AutoTagResult{Updated: updated}, nil
}

func (s *Service) ListTags() (WordTagsResult, error) {
	posList, _ := s.ListPOS()
	sources := make([]string, 0)
	srows, err := s.db.Query(`SELECT DISTINCT source FROM words WHERE source != '' ORDER BY source ASC`)
	if err == nil {
		defer srows.Close()
		for srows.Next() {
			var v string
			if err := srows.Scan(&v); err == nil {
				sources = append(sources, v)
			}
		}
	}
	diffs := make([]string, 0)
	drows, err := s.db.Query(`SELECT DISTINCT difficulty FROM words WHERE difficulty != '' ORDER BY CASE difficulty WHEN '简单' THEN 1 WHEN '中等' THEN 2 WHEN '较难' THEN 3 WHEN '困难' THEN 4 ELSE 5 END ASC`)
	if err == nil {
		defer drows.Close()
		for drows.Next() {
			var v string
			if err := drows.Scan(&v); err == nil {
				diffs = append(diffs, v)
			}
		}
	}
	if posList == nil {
		posList = []string{}
	}
	return WordTagsResult{
		POS:          posList,
		Sources:      sources,
		Difficulties: diffs,
	}, nil
}

// importEntriesWithMeta is defined in autotag.go so it attaches source/difficulty tags on insert/update.
func (s *Service) importEntriesWithMeta(entries map[string]string, mode, source, difficulty string) (ImportResult, error) {
	res := ImportResult{Rejected: make([]ImportRejectedItem, 0)}
	now := timeutil.NowUTC()
	overwrite := strings.ToLower(strings.TrimSpace(mode)) == "overwrite"
	src := strings.TrimSpace(source)
	if src == "" {
		src = "手动导入"
	}

	tx, err := s.db.Begin()
	if err != nil {
		return res, err
	}
	defer tx.Rollback()

	// Preload existing words into memory so duplicate checks are O(1) instead of O(N) full scans per word.
	type existingRow struct {
		id   int64
		diff string
	}
	existingMap := make(map[string]existingRow, 4096)
	erows, err := tx.Query(`SELECT id, LOWER(word), difficulty FROM words`)
	if err != nil {
		return res, err
	}
	for erows.Next() {
		var r existingRow
		var lw string
		if err := erows.Scan(&r.id, &lw, &r.diff); err == nil {
			existingMap[lw] = r
		}
	}
	_ = erows.Close()

	insertStmt, err := tx.Prepare(`INSERT INTO words(word, trans, pos, source, difficulty, created_at) VALUES (?, ?, ?, ?, ?, ?)`)
	if err != nil {
		return res, err
	}
	defer insertStmt.Close()

	updateStmt, err := tx.Prepare(`UPDATE words SET trans = ?, pos = ?, source = ?, difficulty = ? WHERE id = ?`)
	if err != nil {
		return res, err
	}
	defer updateStmt.Close()

	for rawWord, rawTrans := range entries {
		word := strings.TrimSpace(rawWord)
		trans := strings.TrimSpace(rawTrans)
		if word == "" {
			continue
		}
		if trans == "" {
			res.Rejected = append(res.Rejected, ImportRejectedItem{
				Word:   word,
				Trans:  trans,
				Reason: "释义为空",
			})
			continue
		}
		pos, ok := ExtractPOS(trans)
		if !ok {
			res.Rejected = append(res.Rejected, ImportRejectedItem{
				Word:   word,
				Trans:  trans,
				Reason: "缺少带空格的词性标记（如 n. / v. / adj. ）",
			})
			continue
		}
		diff := strings.TrimSpace(difficulty)
		if diff == "" {
			diff = InferDifficulty(word, pos, src)
		}

		lw := strings.ToLower(word)
		if ex, found := existingMap[lw]; found {
			if overwrite {
				finalDiff := pickEasierDifficulty(ex.diff, diff)
				if _, err := updateStmt.Exec(trans, pos, src, finalDiff, ex.id); err != nil {
					return res, err
				}
				existingMap[lw] = existingRow{id: ex.id, diff: finalDiff}
				res.Updated++
			} else {
				res.Rejected = append(res.Rejected, ImportRejectedItem{
					Word:   word,
					Trans:  trans,
					Reason: "单词已存在（当前为跳过模式）",
				})
			}
			continue
		}

		insRes, err := insertStmt.Exec(word, trans, pos, src, diff, now)
		if err != nil {
			return res, err
		}
		newID, _ := insRes.LastInsertId()
		existingMap[lw] = existingRow{id: newID, diff: diff}
		res.Inserted++
	}

	if err := tx.Commit(); err != nil {
		return res, err
	}
	return res, nil
}

const freqListURL = "https://raw.githubusercontent.com/first20hours/google-10000-english/master/google-10000-english-no-swears.txt"

func difficultyRank(d string) int {
	switch strings.TrimSpace(d) {
	case DiffEasy:
		return 1
	case DiffMedium:
		return 2
	case DiffHard:
		return 3
	case DiffExpert:
		return 4
	default:
		return 99
	}
}

func pickEasierDifficulty(a, b string) string {
	ra := difficultyRank(a)
	rb := difficultyRank(b)
	if ra <= rb && ra < 99 {
		return a
	}
	return b
}

func difficultyFromFreqRank(rank int) string {
	switch {
	case rank <= 1500:
		return DiffEasy
	case rank <= 4000:
		return DiffMedium
	case rank <= 8000:
		return DiffHard
	default:
		return DiffExpert
	}
}

// CalibrateDifficultyByFrequency downloads Google 10k English frequency list and grades all words by real usage rank.
func (s *Service) CalibrateDifficultyByFrequency() (CalibrateResult, error) {
	client := &http.Client{Timeout: 20 * time.Second}
	resp, err := client.Get(freqListURL)
	if err != nil {
		return CalibrateResult{}, fmt.Errorf("拉取词频表失败: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return CalibrateResult{}, fmt.Errorf("词频表返回状态码错误: %d", resp.StatusCode)
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 5<<20))
	if err != nil {
		return CalibrateResult{}, fmt.Errorf("读取词频表失败: %w", err)
	}

	freqMap := make(map[string]int, 10500)
	rank := 0
	for _, line := range strings.Split(string(raw), "\n") {
		w := strings.ToLower(strings.TrimSpace(line))
		if w == "" {
			continue
		}
		rank++
		if _, exists := freqMap[w]; !exists {
			freqMap[w] = rank
		}
	}
	if len(freqMap) < 1000 {
		return CalibrateResult{}, fmt.Errorf("词频表内容异常（仅解析出 %d 词）", len(freqMap))
	}

	rows, err := s.db.Query(`SELECT id, word, pos, source, difficulty FROM words`)
	if err != nil {
		return CalibrateResult{}, err
	}
	type item struct {
		id              int64
		word, pos       string
		source, curDiff string
	}
	items := make([]item, 0)
	for rows.Next() {
		var it item
		if err := rows.Scan(&it.id, &it.word, &it.pos, &it.source, &it.curDiff); err == nil {
			items = append(items, it)
		}
	}
	_ = rows.Close()

	tx, err := s.db.Begin()
	if err != nil {
		return CalibrateResult{}, err
	}
	defer tx.Rollback()

	res := CalibrateResult{Total: len(items)}
	for _, it := range items {
		key := strings.ToLower(strings.TrimSpace(it.word))
		var newDiff string
		if r, ok := freqMap[key]; ok {
			res.MatchedFreq++
			newDiff = difficultyFromFreqRank(r)
		} else {
			// Not in top 10k frequent English words: fall back to source syllabus or heuristic, never below 较难 unless syllabus says so.
			fallback := InferDifficulty(it.word, it.pos, it.source)
			if it.source == "" || it.source == "手动导入" || it.source == "网络导入" || it.source == "内置词库" {
				newDiff = DiffExpert
			} else {
				newDiff = fallback
			}
		}

		if newDiff != it.curDiff {
			if _, err := tx.Exec(`UPDATE words SET difficulty = ? WHERE id = ?`, newDiff, it.id); err != nil {
				return CalibrateResult{}, err
			}
			res.Updated++
		}
	}

	if err := tx.Commit(); err != nil {
		return CalibrateResult{}, err
	}
	return res, nil
}
