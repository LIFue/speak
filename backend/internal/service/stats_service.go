package service

import (
	"context"

	"github.com/glm-impl/backend/internal/model"
	"github.com/glm-impl/backend/internal/repository"
)

// StatsService 负责单词排行与查询历史的读取。
type StatsService struct {
	wordRepo    *repository.WordStatRepo
	historyRepo *repository.QueryHistoryRepo
}

// NewStatsService 构造一个 StatsService。
func NewStatsService(wordRepo *repository.WordStatRepo, historyRepo *repository.QueryHistoryRepo) *StatsService {
	return &StatsService{wordRepo: wordRepo, historyRepo: historyRepo}
}

// WordRankItem 是单词排行展示项。
type WordRankItem struct {
	Word          string `json:"word"`
	QueryCount    int64  `json:"query_count"`
	LastQueriedAt string `json:"last_queried_at"`
}

// HistoryItem 是历史记录展示项。
type HistoryItem struct {
	ID            int64  `json:"id"`
	InputText     string `json:"input_text"`
	InputType     string `json:"input_type"`
	Direction     string `json:"direction"`
	ModelConfigID int64  `json:"model_config_id"`
	CreatedAt     string `json:"created_at"`
}

// TopWords 返回前 limit 名单词排行。
func (s *StatsService) TopWords(ctx context.Context, limit int) ([]WordRankItem, error) {
	items, err := s.wordRepo.ListTop(ctx, limit)
	if err != nil {
		return nil, err
	}
	out := make([]WordRankItem, 0, len(items))
	for _, ws := range items {
		out = append(out, WordRankItem{
			Word:          ws.Word,
			QueryCount:    ws.QueryCount,
			LastQueriedAt: formatTime(ws.LastQueriedAt),
		})
	}
	return out, nil
}

// WordDetail 返回单个单词的统计记录。
func (s *StatsService) WordDetail(ctx context.Context, word string) (model.WordStat, error) {
	return s.wordRepo.Get(ctx, word)
}

// RecentHistory 返回最近 limit 条查询历史（不含 result_json，避免列表过大）。
func (s *StatsService) RecentHistory(ctx context.Context, limit int) ([]HistoryItem, error) {
	items, err := s.historyRepo.List(ctx, limit)
	if err != nil {
		return nil, err
	}
	out := make([]HistoryItem, 0, len(items))
	for _, h := range items {
		out = append(out, HistoryItem{
			ID:            h.ID,
			InputText:     h.InputText,
			InputType:     string(h.InputType),
			Direction:     string(h.Direction),
			ModelConfigID: h.ModelConfigID,
			CreatedAt:     formatTime(h.CreatedAt),
		})
	}
	return out, nil
}

// formatTime 统一时间格式。
func formatTime(t interface{ Format(string) string }) string {
	return t.Format("2006-01-02 15:04:05")
}
