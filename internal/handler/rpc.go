package handler

import (
	"context"
	"net/http"

	"connectrpc.com/connect"
	ggbcv1 "github.com/flamendless/ggbc/gen/ggbc/v1"
	"github.com/flamendless/ggbc/internal/convert"
	"github.com/flamendless/ggbc/internal/enums"
	"github.com/flamendless/ggbc/internal/errs"
	"github.com/flamendless/ggbc/internal/port"
	"github.com/flamendless/ggbc/internal/service"
	"github.com/flamendless/ggbc/internal/utils"
	webhandler "github.com/flamendless/ggbc/internal/web/handler"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type AuthHandler struct{ deps webhandler.Deps }

func NewAuthHandler(deps webhandler.Deps) *AuthHandler { return &AuthHandler{deps: deps} }

func (h *AuthHandler) Login(ctx context.Context, req *connect.Request[ggbcv1.LoginRequest]) (*connect.Response[ggbcv1.LoginResponse], error) {
	res, err := h.deps.Auth.Login(ctx, req.Msg.GetEmail(), req.Msg.GetPassword(), rpcClientIP(h.deps, req))
	if err != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, err)
	}
	return connect.NewResponse(&ggbcv1.LoginResponse{
		User: &ggbcv1.User{
			Id: res.UserID, Email: res.Email, UserType: convert.UserTypeToProto(res.UserType),
		},
		AccessToken: res.AccessToken, RefreshToken: res.RefreshToken,
	}), nil
}

func (h *AuthHandler) Logout(ctx context.Context, req *connect.Request[ggbcv1.LogoutRequest]) (*connect.Response[ggbcv1.LogoutResponse], error) {
	c := claimsFromCtx(ctx)
	refresh := req.Msg.GetRefreshToken()
	_ = h.deps.Auth.Logout(ctx, c.UserID, refresh, rpcClientIP(h.deps, req))
	return connect.NewResponse(&ggbcv1.LogoutResponse{}), nil
}

func (h *AuthHandler) Refresh(ctx context.Context, req *connect.Request[ggbcv1.RefreshRequest]) (*connect.Response[ggbcv1.RefreshResponse], error) {
	res, err := h.deps.Auth.Refresh(ctx, req.Msg.GetRefreshToken())
	if err != nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, err)
	}
	return connect.NewResponse(&ggbcv1.RefreshResponse{AccessToken: res.AccessToken, RefreshToken: res.RefreshToken}), nil
}

func (h *AuthHandler) ForgotPassword(ctx context.Context, req *connect.Request[ggbcv1.ForgotPasswordRequest]) (*connect.Response[ggbcv1.ForgotPasswordResponse], error) {
	_ = h.deps.Auth.ForgotPassword(ctx, req.Msg.GetEmail())
	return connect.NewResponse(&ggbcv1.ForgotPasswordResponse{}), nil
}

func (h *AuthHandler) ResetPassword(ctx context.Context, req *connect.Request[ggbcv1.ResetPasswordRequest]) (*connect.Response[ggbcv1.ResetPasswordResponse], error) {
	if err := h.deps.Auth.ResetPassword(ctx, req.Msg.GetToken(), req.Msg.GetNewPassword(), rpcClientIP(h.deps, req)); err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	return connect.NewResponse(&ggbcv1.ResetPasswordResponse{}), nil
}

type UserHandler struct{ deps webhandler.Deps }

func NewUserHandler(deps webhandler.Deps) *UserHandler { return &UserHandler{deps: deps} }

func (h *UserHandler) ListUsers(ctx context.Context, req *connect.Request[ggbcv1.ListUsersRequest]) (*connect.Response[ggbcv1.ListUsersResponse], error) {
	if err := RequirePermission(ctx, h.deps, enums.PERMISSION_USER_MANAGE); err != nil {
		return nil, err
	}
	users, err := h.deps.Auth.ListUsers(ctx)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	out := make([]*ggbcv1.User, 0, len(users))
	for _, u := range users {
		out = append(out, convert.UserToProto(u))
	}
	return connect.NewResponse(&ggbcv1.ListUsersResponse{Users: out}), nil
}

func (h *UserHandler) GetUser(ctx context.Context, req *connect.Request[ggbcv1.GetUserRequest]) (*connect.Response[ggbcv1.GetUserResponse], error) {
	if err := RequirePermission(ctx, h.deps, enums.PERMISSION_USER_MANAGE); err != nil {
		return nil, err
	}
	u, err := h.deps.Auth.GetUser(ctx, req.Msg.GetId())
	if err != nil {
		return nil, connect.NewError(connect.CodeNotFound, err)
	}
	return connect.NewResponse(&ggbcv1.GetUserResponse{User: convert.UserToProto(u)}), nil
}

func (h *UserHandler) CreateUser(ctx context.Context, req *connect.Request[ggbcv1.CreateUserRequest]) (*connect.Response[ggbcv1.CreateUserResponse], error) {
	if err := RequirePermission(ctx, h.deps, enums.PERMISSION_USER_MANAGE); err != nil {
		return nil, err
	}
	u, err := h.deps.Auth.CreateUser(ctx, req.Msg.GetEmail(), req.Msg.GetPassword(), convert.UserTypeFromProto(req.Msg.GetUserType()), req.Msg.GetFirstName(), req.Msg.GetLastName())
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	return connect.NewResponse(&ggbcv1.CreateUserResponse{User: convert.UserToProto(u)}), nil
}

func (h *UserHandler) UpdateUser(ctx context.Context, req *connect.Request[ggbcv1.UpdateUserRequest]) (*connect.Response[ggbcv1.UpdateUserResponse], error) {
	return nil, connect.NewError(connect.CodeUnimplemented, errs.ErrInternal)
}

func (h *UserHandler) SetUserType(ctx context.Context, req *connect.Request[ggbcv1.SetUserTypeRequest]) (*connect.Response[ggbcv1.SetUserTypeResponse], error) {
	if err := RequirePermission(ctx, h.deps, enums.PERMISSION_USER_MANAGE); err != nil {
		return nil, err
	}
	c := claimsFromCtx(ctx)
	u, err := h.deps.Auth.SetUserType(ctx, c.UserID, req.Msg.GetId(), convert.UserTypeFromProto(req.Msg.GetUserType()), rpcClientIP(h.deps, req))
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	return connect.NewResponse(&ggbcv1.SetUserTypeResponse{User: convert.UserToProto(u)}), nil
}

func (h *UserHandler) DeactivateUser(ctx context.Context, req *connect.Request[ggbcv1.DeactivateUserRequest]) (*connect.Response[ggbcv1.DeactivateUserResponse], error) {
	if err := RequirePermission(ctx, h.deps, enums.PERMISSION_USER_MANAGE); err != nil {
		return nil, err
	}
	c := claimsFromCtx(ctx)
	u, err := h.deps.Auth.DeactivateUser(ctx, c.UserID, req.Msg.GetId(), rpcClientIP(h.deps, req))
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	return connect.NewResponse(&ggbcv1.DeactivateUserResponse{User: convert.UserToProto(u)}), nil
}

type LessonHandler struct{ deps webhandler.Deps }

func NewLessonHandler(deps webhandler.Deps) *LessonHandler { return &LessonHandler{deps: deps} }

func (h *LessonHandler) ListLessons(ctx context.Context, req *connect.Request[ggbcv1.ListLessonsRequest]) (*connect.Response[ggbcv1.ListLessonsResponse], error) {
	lessons, err := h.deps.Lessons.List(ctx, convert.LessonStatusFromProto(req.Msg.GetStatus()), 50, 0)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	out := make([]*ggbcv1.Lesson, 0, len(lessons))
	for _, l := range lessons {
		out = append(out, convert.LessonToProto(l))
	}
	return connect.NewResponse(&ggbcv1.ListLessonsResponse{Lessons: out}), nil
}

func (h *LessonHandler) GetLesson(ctx context.Context, req *connect.Request[ggbcv1.GetLessonRequest]) (*connect.Response[ggbcv1.GetLessonResponse], error) {
	l, err := h.deps.Lessons.Get(ctx, req.Msg.GetId())
	if err != nil {
		return nil, connect.NewError(connect.CodeNotFound, err)
	}
	return connect.NewResponse(&ggbcv1.GetLessonResponse{Lesson: convert.LessonToProto(l)}), nil
}

func (h *LessonHandler) CreateLesson(ctx context.Context, req *connect.Request[ggbcv1.CreateLessonRequest]) (*connect.Response[ggbcv1.CreateLessonResponse], error) {
	if err := RequirePermission(ctx, h.deps, enums.PERMISSION_LESSON_MANAGE); err != nil {
		return nil, err
	}
	c := claimsFromCtx(ctx)
	l, err := h.deps.Lessons.Create(ctx, service.LessonInput{
		Title: req.Msg.GetTitle(), Slug: req.Msg.GetSlug(), Description: req.Msg.GetDescription(),
		ScriptureRef: req.Msg.GetScriptureRef(), BibleBook: enums.ParseBibleBookToEnum(req.Msg.GetBibleBook()),
		SeriesID: req.Msg.GetSeriesId(), SourceType: convert.LessonSourceTypeFromProto(req.Msg.GetSourceType()),
		GDriveURL: req.Msg.GetGdriveUrl(), TagNames: req.Msg.GetTagNames(), CreatedBy: c.UserID,
	}, nil, "", 0, rpcClientIP(h.deps, req))
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	return connect.NewResponse(&ggbcv1.CreateLessonResponse{Lesson: convert.LessonToProto(l)}), nil
}

func (h *LessonHandler) UpdateLesson(ctx context.Context, req *connect.Request[ggbcv1.UpdateLessonRequest]) (*connect.Response[ggbcv1.UpdateLessonResponse], error) {
	return nil, connect.NewError(connect.CodeUnimplemented, errs.ErrInternal)
}

func (h *LessonHandler) PublishLesson(ctx context.Context, req *connect.Request[ggbcv1.PublishLessonRequest]) (*connect.Response[ggbcv1.PublishLessonResponse], error) {
	if err := RequirePermission(ctx, h.deps, enums.PERMISSION_LESSON_MANAGE); err != nil {
		return nil, err
	}
	c := claimsFromCtx(ctx)
	l, err := h.deps.Lessons.Publish(ctx, c.UserID, req.Msg.GetId(), rpcClientIP(h.deps, req))
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	return connect.NewResponse(&ggbcv1.PublishLessonResponse{Lesson: convert.LessonToProto(l)}), nil
}

func (h *LessonHandler) DeleteLesson(ctx context.Context, req *connect.Request[ggbcv1.DeleteLessonRequest]) (*connect.Response[ggbcv1.DeleteLessonResponse], error) {
	if err := RequirePermission(ctx, h.deps, enums.PERMISSION_LESSON_MANAGE); err != nil {
		return nil, err
	}
	c := claimsFromCtx(ctx)
	if err := h.deps.Lessons.Delete(ctx, c.UserID, req.Msg.GetId(), rpcClientIP(h.deps, req)); err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	return connect.NewResponse(&ggbcv1.DeleteLessonResponse{}), nil
}

func (h *LessonHandler) SearchLessons(ctx context.Context, req *connect.Request[ggbcv1.SearchLessonsRequest]) (*connect.Response[ggbcv1.SearchLessonsResponse], error) {
	lessons, err := h.deps.Lessons.Search(ctx, req.Msg.GetQuery(), 50, 0)
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	out := make([]*ggbcv1.Lesson, 0, len(lessons))
	for _, l := range lessons {
		out = append(out, convert.LessonToProto(l))
	}
	return connect.NewResponse(&ggbcv1.SearchLessonsResponse{Lessons: out}), nil
}

func (h *LessonHandler) ListSeries(ctx context.Context, req *connect.Request[ggbcv1.ListSeriesRequest]) (*connect.Response[ggbcv1.ListSeriesResponse], error) {
	series, err := h.deps.Lessons.ListSeries(ctx)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	out := make([]*ggbcv1.LessonSeries, 0, len(series))
	for _, s := range series {
		out = append(out, &ggbcv1.LessonSeries{Id: s.ID, Title: s.Title, Slug: s.Slug, Description: s.Description})
	}
	return connect.NewResponse(&ggbcv1.ListSeriesResponse{Series: out}), nil
}

func (h *LessonHandler) ListTags(ctx context.Context, req *connect.Request[ggbcv1.ListTagsRequest]) (*connect.Response[ggbcv1.ListTagsResponse], error) {
	tags, err := h.deps.Lessons.ListTags(ctx)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	out := make([]*ggbcv1.Tag, 0, len(tags))
	for _, t := range tags {
		out = append(out, &ggbcv1.Tag{Id: t.ID, Name: t.Name})
	}
	return connect.NewResponse(&ggbcv1.ListTagsResponse{Tags: out}), nil
}

type ContentHandler struct{ deps webhandler.Deps }

func NewContentHandler(deps webhandler.Deps) *ContentHandler { return &ContentHandler{deps: deps} }

func (h *ContentHandler) ListPages(ctx context.Context, req *connect.Request[ggbcv1.ListPagesRequest]) (*connect.Response[ggbcv1.ListPagesResponse], error) {
	pages, err := h.deps.Content.List(ctx)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	out := make([]*ggbcv1.ContentPage, 0, len(pages))
	for _, p := range pages {
		out = append(out, convert.ContentToProto(p))
	}
	return connect.NewResponse(&ggbcv1.ListPagesResponse{Pages: out}), nil
}

func (h *ContentHandler) GetPage(ctx context.Context, req *connect.Request[ggbcv1.GetPageRequest]) (*connect.Response[ggbcv1.GetPageResponse], error) {
	p, err := h.deps.Content.GetByKey(ctx, convert.ContentPageKeyFromProto(req.Msg.GetPageKey()))
	if err != nil {
		return nil, connect.NewError(connect.CodeNotFound, err)
	}
	return connect.NewResponse(&ggbcv1.GetPageResponse{Page: convert.ContentToProto(p)}), nil
}

func (h *ContentHandler) UpsertPage(ctx context.Context, req *connect.Request[ggbcv1.UpsertPageRequest]) (*connect.Response[ggbcv1.UpsertPageResponse], error) {
	if err := RequirePermission(ctx, h.deps, enums.PERMISSION_CONTENT_MANAGE); err != nil {
		return nil, err
	}
	c := claimsFromCtx(ctx)
	p, err := h.deps.Content.Upsert(ctx, c.UserID, convert.ContentPageKeyFromProto(req.Msg.GetPageKey()), req.Msg.GetTitle(), req.Msg.GetBodyHtml(), req.Msg.GetSortOrder(), rpcClientIP(h.deps, req))
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	return connect.NewResponse(&ggbcv1.UpsertPageResponse{Page: convert.ContentToProto(p)}), nil
}

func (h *ContentHandler) PublishPage(ctx context.Context, req *connect.Request[ggbcv1.PublishPageRequest]) (*connect.Response[ggbcv1.PublishPageResponse], error) {
	if err := RequirePermission(ctx, h.deps, enums.PERMISSION_CONTENT_MANAGE); err != nil {
		return nil, err
	}
	c := claimsFromCtx(ctx)
	p, err := h.deps.Content.Publish(ctx, c.UserID, convert.ContentPageKeyFromProto(req.Msg.GetPageKey()), rpcClientIP(h.deps, req))
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	return connect.NewResponse(&ggbcv1.PublishPageResponse{Page: convert.ContentToProto(p)}), nil
}

type AuditHandler struct{ deps webhandler.Deps }

func NewAuditHandler(deps webhandler.Deps) *AuditHandler { return &AuditHandler{deps: deps} }

func (h *AuditHandler) ListAuditLogs(ctx context.Context, req *connect.Request[ggbcv1.ListAuditLogsRequest]) (*connect.Response[ggbcv1.ListAuditLogsResponse], error) {
	if err := RequirePermission(ctx, h.deps, enums.PERMISSION_AUDIT_READ); err != nil {
		return nil, err
	}
	logs, err := h.deps.Audit.List(ctx, 100, 0)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	out := make([]*ggbcv1.AuditLogEntry, 0, len(logs))
	for _, l := range logs {
		out = append(out, &ggbcv1.AuditLogEntry{
			Id: l.ID, UserId: l.UserID.String,
			Module:   convert.AuditModuleToProto(enums.ParseAuditModuleToEnum(l.Module)),
			Activity: convert.AuditActivityToProto(enums.ParseAuditActivityToEnum(l.Activity)),
			IpAddress: l.IpAddress, OldValue: l.OldValue, NewValue: l.NewValue,
			Remarks: l.Remarks, RecordRef: l.RecordRef,
			CreatedAt: timestamppb.New(l.CreatedAt),
		})
	}
	return connect.NewResponse(&ggbcv1.ListAuditLogsResponse{Entries: out}), nil
}

type MediaHandler struct{ deps webhandler.Deps }

func NewMediaHandler(deps webhandler.Deps) *MediaHandler { return &MediaHandler{deps: deps} }

func (h *MediaHandler) ListMedia(ctx context.Context, req *connect.Request[ggbcv1.ListMediaRequest]) (*connect.Response[ggbcv1.ListMediaResponse], error) {
	assets, err := h.deps.Media.List(ctx)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	out := make([]*ggbcv1.MediaAsset, 0, len(assets))
	for _, a := range assets {
		out = append(out, &ggbcv1.MediaAsset{Id: a.ID, Title: a.Title, AltText: a.AltText})
	}
	return connect.NewResponse(&ggbcv1.ListMediaResponse{Assets: out}), nil
}

func claimsFromCtx(ctx context.Context) port.TokenClaims {
	if c, ok := ctx.Value(claimsKey).(*port.TokenClaims); ok && c != nil {
		return *c
	}
	return port.TokenClaims{}
}

func rpcClientIP(deps webhandler.Deps, req connect.AnyRequest) string {
	r := &http.Request{
		RemoteAddr: req.Peer().Addr,
		Header:     req.Header(),
	}
	return utils.ClientIP(r, deps.Cfg.TrustedProxies)
}
