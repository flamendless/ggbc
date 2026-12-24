package handler

import (
	"net/http"
	"strings"

	"github.com/flamendless/ggbc/internal/enums"
	"github.com/flamendless/ggbc/internal/utils"
	"github.com/flamendless/ggbc/web/templates/pages"
)

func (p *Pages) AdminAudit(w http.ResponseWriter, r *http.Request) {
	claims, ok := p.requirePermission(w, r, enums.PERMISSION_AUDIT_READ)
	if !ok {
		return
	}
	ctx := r.Context()
	modFilter := strings.TrimSpace(strings.ToUpper(r.URL.Query().Get("module")))
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	logs, _ := p.deps.Audit.List(ctx, 100, 0)
	tz := p.deps.Cfg.DefaultTimezone
	var items []pages.AuditTimelineItem
	for _, l := range logs {
		if modFilter != "" && modFilter != "ALL" && l.Module != modFilter {
			continue
		}
		detail := auditDetailLabel(l)
		if q != "" && !stringsContainsFold(l.Module, q) && !stringsContainsFold(detail, q) && !stringsContainsFold(l.Activity, q) {
			continue
		}
		items = append(items, pages.AuditTimelineItem{
			Module: l.Module, Activity: auditActionLabel(l), Detail: detail,
			Actor:     p.auditActorLabel(ctx, l.UserID),
			TimeLabel: utils.FormatTimeDisplay(l.CreatedAt, tz),
			DateGroup: utils.FormatTimeDisplay(l.CreatedAt, tz),
		})
	}
	data := pages.AuditPageData{Items: items, Query: q, ModuleFilter: modFilter}
	toastMsg, successMsg := p.adminFlash(w, r, "", "")
	_ = pages.AdminAudit(data, p.adminNavVisible(claims), toastMsg, successMsg).Render(ctx, w)
}

func stringsContainsFold(s, sub string) bool {
	return strings.Contains(strings.ToLower(s), strings.ToLower(sub))
}