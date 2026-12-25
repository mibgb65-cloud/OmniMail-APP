package ai

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"omnimail/internal/apperr"
	"omnimail/internal/config"
	"omnimail/internal/profilemgr"
)

type GetCachedMailTranslationRequest struct {
	ProfileID      string `json:"profileId"`
	MailID         string `json:"mailId"`
	Provider       string `json:"provider"`
	Target         string `json:"target"`
	IncludeSubject bool   `json:"includeSubject"`
}

type CachedMailTranslation struct {
	MailTranslation
	Found     bool   `json:"found"`
	Status    string `json:"status"`
	UpdatedAt int64  `json:"updatedAt"`
}

type translationCacheKey struct {
	mailID, target, provider, engine string
	includeSubject                   bool
}

func translationEngineKey(s config.AppSettings) string {
	switch s.TranslationProvider {
	case config.TranslationProviderAI:
		provider, base, _ := config.ResolveAiEndpoint(s.AiProvider, s.AiBaseURL)
		model := strings.TrimSpace(s.AiModel)
		if config.AiPresetBaseURL(provider) != "" {
			return provider + ":" + model
		}
		// 同名模型可能来自不同的自定义服务，旧键无法判定来源。
		return fmt.Sprintf("ai:%s:%x:%s", provider, sha256.Sum256([]byte(base)), model)
	case config.TranslationProviderFree:
		return "free:" + strings.TrimSpace(s.TranslationEndpoint)
	case config.TranslationProviderLibre:
		return fmt.Sprintf("libre:%x", sha256.Sum256([]byte(s.TranslationLibreEndpoint)))
	default:
		return s.TranslationProvider
	}
}

func (g *Gateway) GetCachedMailTranslation(ctx context.Context, sess *profilemgr.Session, req GetCachedMailTranslationRequest) (CachedMailTranslation, error) {
	settings := config.LoadProfileSettings(sess.ProfileDir)
	id := strings.TrimSpace(req.MailID)
	if req.ProfileID != sess.Meta.ID || id == "" || len(id) > 512 || translationLanguages[req.Target] == "" || req.Provider != settings.TranslationProvider {
		return CachedMailTranslation{}, apperr.New(apperr.CodeInvalidInput, "邮件或翻译设置无效")
	}
	key := translationCacheKey{id, req.Target, req.Provider, translationEngineKey(settings), req.IncludeSubject}
	var found bool
	if err := sess.DB.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM mail_translations WHERE `+translationIdentity+`)`,
		id, key.target, key.provider, key.engine, key.includeSubject).Scan(&found); err != nil {
		return CachedMailTranslation{}, apperr.New(apperr.CodeInternal, "无法读取本地译文")
	}
	if !found {
		return CachedMailTranslation{}, nil
	}
	in, err := prepareMailTranslation(ctx, sess.DB, key, false)
	if err != nil {
		return CachedMailTranslation{}, err
	}
	c, err := loadMailTranslationCache(ctx, sess.DB, key, in)
	c.ProfileID = req.ProfileID
	return c, err
}

const translationIdentity = `mail_id=? AND target_lang=? AND provider=? AND engine_key=? AND include_subject=?`

func loadMailTranslationCache(ctx context.Context, db *sql.DB, k translationCacheKey, in translationInput) (CachedMailTranslation, error) {
	var c CachedMailTranslation
	var raw string
	var failedSegs int
	err := db.QueryRowContext(ctx, `SELECT segments_json,source_lang,failure_message,failed_segments,updated_at FROM mail_translations
	WHERE `+translationIdentity+` AND content_hash=?`,
		k.mailID, k.target, k.provider, k.engine, k.includeSubject, in.hash).Scan(&raw, &c.Source, &c.FailureMessage, &failedSegs, &c.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return c, nil
	}
	if err != nil {
		return c, apperr.New(apperr.CodeInternal, "无法读取本地译文")
	}
	var saved map[string]string
	if json.Unmarshal([]byte(raw), &saved) != nil {
		return CachedMailTranslation{}, nil
	}
	c.Segments = make(map[string]string)
	c.TotalSegments, c.TotalBatches = len(in.all), len(in.batches)
	for _, batch := range in.batches {
		count := 0
		for _, seg := range batch {
			if s := saved[seg]; strings.TrimSpace(s) != "" {
				c.Segments[seg] = s
				count++
			}
		}
		if count == len(batch) {
			c.CompletedBatches++
		}
	}
	c.CompletedSegments = len(c.Segments)
	rem := max(0, c.TotalSegments-c.CompletedSegments)
	c.FailedSegments = min(max(0, failedSegs), rem)
	c.Subject, c.Target, c.MailID = c.Segments[in.subject], k.target, k.mailID
	c.Status = translationStatus(c.MailTranslation)
	c.Found, c.Cached = true, true
	return c, nil
}

func translationStatus(r MailTranslation) string {
	if r.CompletedSegments == r.TotalSegments {
		return "complete"
	}
	return "partial"
}

func upsertMailTranslationCache(ctx context.Context, db *sql.DB, k translationCacheKey, hash string, r MailTranslation) error {
	raw, err := json.Marshal(r.Segments)
	if err != nil {
		return err
	}
	failed := min(max(0, r.FailedSegments), max(0, r.TotalSegments-r.CompletedSegments))
	_, err = db.ExecContext(ctx, `INSERT INTO mail_translations(mail_id,target_lang,provider,engine_key,include_subject,
	source_lang,subject_translated,segments_json,total_segments,completed_segments,failed_segments,status,failure_message,content_hash,updated_at)
	VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?) ON CONFLICT(mail_id,target_lang,provider,engine_key,include_subject) DO UPDATE SET
	source_lang=excluded.source_lang,subject_translated=excluded.subject_translated,segments_json=excluded.segments_json,
	total_segments=excluded.total_segments,completed_segments=excluded.completed_segments,failed_segments=excluded.failed_segments,
	status=excluded.status,failure_message=excluded.failure_message,content_hash=excluded.content_hash,updated_at=excluded.updated_at`,
		k.mailID, k.target, k.provider, k.engine, k.includeSubject, r.Source, r.Subject, string(raw),
		r.TotalSegments, r.CompletedSegments, failed, translationStatus(r), r.FailureMessage, hash, time.Now().UnixMilli())
	if err != nil {
		return apperr.New(apperr.CodeInternal, "无法保存本地翻译进度")
	}
	return nil
}
