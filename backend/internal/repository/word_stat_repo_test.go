package repository_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/glm-impl/backend/internal/model"
	"github.com/glm-impl/backend/internal/repository"
)

// TestWordStatIncrement 排序覆盖单次、重复累加与排序。
func TestWordStatIncrement(t *testing.T) {
	ctx := context.Background()
	db := newTestDB(t)
	repo := repository.NewWordStatRepo(db)

	require.NoError(t, repo.Increment(ctx, "apple"))
	require.NoError(t, repo.Increment(ctx, "apple"))
	require.NoError(t, repo.Increment(ctx, "banana"))
	require.NoError(t, repo.Increment(ctx, "cherry"))
	require.NoError(t, repo.Increment(ctx, "cherry"))
	require.NoError(t, repo.Increment(ctx, "cherry"))

	// 单条计数正确。
	ws, err := repo.Get(ctx, "apple")
	require.NoError(t, err)
	require.EqualValues(t, 2, ws.QueryCount)

	// 排序：cherry(3) > apple(2) > banana(1)。
	top, err := repo.ListTop(ctx, 10)
	require.NoError(t, err)
	require.Len(t, top, 3)
	require.Equal(t, "cherry", top[0].Word)
	require.Equal(t, "apple", top[1].Word)
	require.Equal(t, "banana", top[2].Word)

	// limit 生效。
	top1, err := repo.ListTop(ctx, 1)
	require.NoError(t, err)
	require.Len(t, top1, 1)
	require.Equal(t, "cherry", top1[0].Word)
}

// TestWordStatGetNotFound 不存在的单词返回 ErrNotFound。
func TestWordStatGetNotFound(t *testing.T) {
	ctx := context.Background()
	db := newTestDB(t)
	repo := repository.NewWordStatRepo(db)
	_, err := repo.Get(ctx, "ghost")
	require.ErrorIs(t, err, repository.ErrNotFound)
}

// TestQueryHistoryFlow 历史写入与最近结果查询。
func TestQueryHistoryFlow(t *testing.T) {
	ctx := context.Background()
	db := newTestDB(t)
	repo := repository.NewQueryHistoryRepo(db)

	_, err := repo.Create(ctx, model.QueryHistory{
		InputText: "apple", InputType: model.InputTypeWord, Direction: model.DirectionEnToZh,
		ResultJSON: `{"v":1}`, ModelConfigID: 1,
	})
	require.NoError(t, err)

	// 再写一条同词新结果。
	_, err = repo.Create(ctx, model.QueryHistory{
		InputText: "apple", InputType: model.InputTypeWord, Direction: model.DirectionEnToZh,
		ResultJSON: `{"v":2}`, ModelConfigID: 1,
	})
	require.NoError(t, err)

	// 最近结果应是 v2。
	latest, err := repo.FindLatestWordResult(ctx, "apple")
	require.NoError(t, err)
	require.Equal(t, `{"v":2}`, latest.ResultJSON)

	// 列表返回 2 条。
	list, err := repo.List(ctx, 10)
	require.NoError(t, err)
	require.Len(t, list, 2)
}
