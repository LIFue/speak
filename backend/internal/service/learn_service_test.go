package service_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/glm-impl/backend/internal/model"
	"github.com/glm-impl/backend/internal/repository"
	"github.com/glm-impl/backend/internal/service"
)

// newServiceWithDB 装配一套基于内存库的 service 依赖，返回各 repo 与 service。
type services struct {
	configRepo *repository.ModelConfigRepo
	wordRepo   *repository.WordStatRepo
	histRepo   *repository.QueryHistoryRepo
	configSvc  *service.ConfigService
	learnSvc   *service.LearnService
	statsSvc   *service.StatsService
}

func setupServices(t *testing.T, client *fakeLLMClient) services {
	t.Helper()
	ctx := context.Background()
	db := newMemoryDB(t)
	configRepo := repository.NewModelConfigRepo(db)
	wordRepo := repository.NewWordStatRepo(db)
	histRepo := repository.NewQueryHistoryRepo(db)

	// 预置一个默认配置。
	_, err := configRepo.Create(ctx, model.ModelConfig{
		Name: "默认", Provider: model.ProviderOpenAICompatible, BaseURL: "http://x", Model: "m", APIKey: "k", IsDefault: true,
	})
	require.NoError(t, err)

	return services{
		configRepo: configRepo,
		wordRepo:   wordRepo,
		histRepo:   histRepo,
		configSvc:  service.NewConfigService(configRepo, client),
		learnSvc:   service.NewLearnService(histRepo, wordRepo, configRepo, client),
		statsSvc:   service.NewStatsService(wordRepo, histRepo),
	}
}

// TestEnToZhWord 单词查询返回结构化结果、写历史、累加排行。
func TestEnToZhWord(t *testing.T) {
	client := &fakeLLMClient{Responses: []string{
		`{"word":"apple","phonetics":[{"notation":"IPA","value":"/ˈæp.əl/"}],"parts_of_speech":[{"pos":"名词","definitions":["苹果"]}]}`,
	}}
	svcs := setupServices(t, client)
	ctx := context.Background()

	res, err := svcs.learnSvc.EnToZh(ctx, service.EnToZhRequest{Text: "Apple"})
	require.NoError(t, err)
	require.Equal(t, model.InputTypeWord, res.InputType)
	require.False(t, res.Cached)
	require.NotNil(t, res.Result.Word)
	require.Equal(t, "apple", res.Result.Word.Word)

	// 排行应有一条 apple=1。
	top, err := svcs.statsSvc.TopWords(ctx, 10)
	require.NoError(t, err)
	require.Len(t, top, 1)
	require.Equal(t, "apple", top[0].Word)
	require.EqualValues(t, 1, top[0].QueryCount)

	// 历史一条。
	hist, err := svcs.statsSvc.RecentHistory(ctx, 10)
	require.NoError(t, err)
	require.Len(t, hist, 1)
	require.Equal(t, "apple", hist[0].InputText)
}

// TestEnToZhWordRepeatCache 同词再查时复用最近结果但仍累加次数。
func TestEnToZhWordRepeatCache(t *testing.T) {
	client := &fakeLLMClient{Responses: []string{
		`{"word":"apple","parts_of_speech":[{"pos":"名词","definitions":["苹果"]}]}`,
	}}
	svcs := setupServices(t, client)
	ctx := context.Background()

	// 第一次真实查询。
	_, err := svcs.learnSvc.EnToZh(ctx, service.EnToZhRequest{Text: "apple"})
	require.NoError(t, err)
	// 第二次用缓存复用（不应再消耗 Responses）。
	res, err := svcs.learnSvc.EnToZh(ctx, service.EnToZhRequest{Text: "apple", UseCache: true})
	require.NoError(t, err)
	require.True(t, res.Cached)

	// 排行 apple=2。
	top, err := svcs.statsSvc.TopWords(ctx, 10)
	require.NoError(t, err)
	require.EqualValues(t, 2, top[0].QueryCount)
}

// TestEnToZhPhrase 短语查询不计入排行。
func TestEnToZhPhrase(t *testing.T) {
	client := &fakeLLMClient{Responses: []string{
		`{"input_type":"phrase","translation":"组成","explanation":"解释"}`,
	}}
	svcs := setupServices(t, client)
	ctx := context.Background()

	res, err := svcs.learnSvc.EnToZh(ctx, service.EnToZhRequest{Text: "make up"})
	require.NoError(t, err)
	require.Equal(t, model.InputTypePhrase, res.InputType)
	require.NotNil(t, res.Result.PhraseSentence)

	// 排行为空（短语不计入）。
	top, err := svcs.statsSvc.TopWords(ctx, 10)
	require.NoError(t, err)
	require.Empty(t, top)

	// 历史有一条。
	hist, err := svcs.statsSvc.RecentHistory(ctx, 10)
	require.NoError(t, err)
	require.Len(t, hist, 1)
}

// TestEnToZhSentence 句子查询含难点单词。
func TestEnToZhSentence(t *testing.T) {
	client := &fakeLLMClient{Responses: []string{
		`{"input_type":"sentence","translation":"我对此感到遗憾。","explanation":"说明","key_vocabulary":[{"word":"regret","meaning_cn":"遗憾"}]}`,
	}}
	svcs := setupServices(t, client)
	ctx := context.Background()

	res, err := svcs.learnSvc.EnToZh(ctx, service.EnToZhRequest{Text: "I regret it."})
	require.NoError(t, err)
	require.Equal(t, model.InputTypeSentence, res.InputType)
	require.Len(t, res.Result.PhraseSentence.KeyVocabulary, 1)
	require.Equal(t, "regret", res.Result.PhraseSentence.KeyVocabulary[0].Word)
}

// TestZhToEn 中转英返回多表达与推荐。
func TestZhToEn(t *testing.T) {
	client := &fakeLLMClient{Responses: []string{
		`{"recommendation":"I'm sorry.","reason":"最通用","expressions":[{"english":"I'm sorry.","meaning_cn":"对不起","formality":"neutral","example":"I'm sorry."},{"english":"My bad.","meaning_cn":"我的错","formality":"casual","example":"My bad."}]}`,
	}}
	svcs := setupServices(t, client)
	ctx := context.Background()

	res, err := svcs.learnSvc.ZhToEn(ctx, service.ZhToEnRequest{Text: "对不起"})
	require.NoError(t, err)
	require.NotNil(t, res.Result.Translations)
	require.Len(t, res.Result.Translations.Expressions, 2)
	require.Equal(t, "I'm sorry.", res.Result.Translations.Recommendation)

	// 历史记录方向为 zh_to_en。
	hist, err := svcs.statsSvc.RecentHistory(ctx, 10)
	require.NoError(t, err)
	require.Len(t, hist, 1)
	require.Equal(t, string(model.DirectionZhToEn), hist[0].Direction)
}

// TestEnToZhParseFailRetry 模型返回非 JSON，重试后成功。
func TestEnToZhParseFailRetry(t *testing.T) {
	// 第一次返回非 JSON，第二次返回合法 JSON。
	client := &fakeLLMClient{Responses: []string{
		`这不是 JSON，是一些解释文字。`,
		`{"word":"apple","parts_of_speech":[{"pos":"名词","definitions":["苹果"]}]}`,
	}}
	svcs := setupServices(t, client)
	ctx := context.Background()

	res, err := svcs.learnSvc.EnToZh(ctx, service.EnToZhRequest{Text: "apple"})
	require.NoError(t, err)
	require.Equal(t, "apple", res.Result.Word.Word)
	// 触发了一次重试，共两次调用。
	require.Len(t, client.calls, 2)
}

// TestEnToZhPersistParseFail 两次都返回非 JSON 时报错。
func TestEnToZhPersistParseFail(t *testing.T) {
	client := &fakeLLMClient{Responses: []string{
		`bad1`, `bad2`,
	}}
	svcs := setupServices(t, client)
	ctx := context.Background()

	_, err := svcs.learnSvc.EnToZh(ctx, service.EnToZhRequest{Text: "apple"})
	require.Error(t, err)
}

// TestEnToZhNoDefault 无默认配置时报清晰错误。
func TestEnToZhNoDefault(t *testing.T) {
	client := &fakeLLMClient{}
	db := newMemoryDB(t)
	histRepo := repository.NewQueryHistoryRepo(db)
	wordRepo := repository.NewWordStatRepo(db)
	configRepo := repository.NewModelConfigRepo(db) // 不预置默认
	learnSvc := service.NewLearnService(histRepo, wordRepo, configRepo, client)

	_, err := learnSvc.EnToZh(context.Background(), service.EnToZhRequest{Text: "apple"})
	require.Error(t, err)
	require.Contains(t, err.Error(), "默认模型")
}

// TestConfigCRUDThroughService 配置服务 CRUD 与掩码。
func TestConfigCRUDThroughService(t *testing.T) {
	client := &fakeLLMClient{}
	svcs := setupServices(t, client)
	ctx := context.Background()

	pub, err := svcs.configSvc.Create(ctx, service.ConfigInput{
		Name: "新配置", Provider: "openai_compatible", BaseURL: "http://y", Model: "m2", APIKey: "sk-UNIQUETOPSECRETVALUE", IsDefault: true,
	})
	require.NoError(t, err)
	// 掩码不泄露完整明文；核心密钥片段被省略号替换。
	require.NotContains(t, pub.APIKeyMasked, "UNIQUETOPSECRET")
	require.NotContains(t, pub.APIKeyMasked, "SECRETVALUE")
	require.True(t, pub.APIKeySet)
	require.True(t, pub.IsDefault)

	// 之前的默认被取消。
	list, err := svcs.configSvc.List(ctx)
	require.NoError(t, err)
	defCount := 0
	for _, c := range list {
		if c.IsDefault {
			defCount++
		}
	}
	require.Equal(t, 1, defCount)

	// 更新（不传 key 保留原 key）。
	updated, err := svcs.configSvc.Update(ctx, pub.ID, service.ConfigInput{
		Name: "新配置2", Provider: "openai_compatible", BaseURL: "http://y", Model: "m3", APIKey: "",
	})
	require.NoError(t, err)
	require.Equal(t, "新配置2", updated.Name)

	// 删除。
	require.NoError(t, svcs.configSvc.Delete(ctx, pub.ID))
}

// TestConfigServiceMaskJSON 序列化为 JSON 后不含明文 key。
func TestConfigServiceMaskJSON(t *testing.T) {
	client := &fakeLLMClient{}
	svcs := setupServices(t, client)
	ctx := context.Background()

	pub, err := svcs.configSvc.Create(ctx, service.ConfigInput{
		Name: "x", Provider: "openai_compatible", BaseURL: "u", Model: "m", APIKey: "sk-PLAINTEXTSECRETHERE",
	})
	require.NoError(t, err)

	b, err := json.Marshal(pub)
	require.NoError(t, err)
	str := string(b)
	// 完整明文不得出现在序列化结果中。
	require.NotContains(t, str, "PLAINTEXTSECRETHERE")
	require.NotContains(t, str, "PLAINTEXT")
}

// TestConfigTest 可用性测试在 fake 下返回 OK。
func TestConfigTest(t *testing.T) {
	client := &fakeLLMClient{Responses: []string{`{"ok":true}`}}
	svcs := setupServices(t, client)
	ctx := context.Background()

	// 找到默认配置 id。
	list, err := svcs.configSvc.List(ctx)
	require.NoError(t, err)
	var defID int64
	for _, c := range list {
		if c.IsDefault {
			defID = c.ID
		}
	}
	require.NotZero(t, defID)

	res, err := svcs.configSvc.Test(ctx, defID)
	require.NoError(t, err)
	require.True(t, res.OK)
}

// TestConfigTestFail 调用失败时返回 OK=false 且不抛错。
func TestConfigTestFail(t *testing.T) {
	client := &fakeLLMClient{Err: errors.New("dial tcp: connection refused")}
	svcs := setupServices(t, client)
	ctx := context.Background()

	list, _ := svcs.configSvc.List(ctx)
	var defID int64
	for _, c := range list {
		if c.IsDefault {
			defID = c.ID
		}
	}
	res, err := svcs.configSvc.Test(ctx, defID)
	require.NoError(t, err)
	require.False(t, res.OK)
}

// TestGetWordDetail 通过排行/难点单词点击复用历史结果。
func TestGetWordDetail(t *testing.T) {
	client := &fakeLLMClient{Responses: []string{
		`{"word":"apple","parts_of_speech":[{"pos":"名词","definitions":["苹果"]}]}`,
	}}
	svcs := setupServices(t, client)
	ctx := context.Background()

	_, err := svcs.learnSvc.EnToZh(ctx, service.EnToZhRequest{Text: "apple"})
	require.NoError(t, err)

	detail, err := svcs.learnSvc.GetWordDetail(ctx, "apple")
	require.NoError(t, err)
	require.Equal(t, "apple", detail.Result.Word.Word)
}
