package http

import (
	"net/http"
	"time"

	"github.com/wichat/wichat/backend/api-gateway/internal/middleware"
)

// Register mounts chat message routes on mux.
func Register(mux *http.ServeMux, h Handler) {
	ipGuard := middleware.NewLimiter(5000, time.Minute)
	messageLimit := middleware.NewLimiter(40, time.Minute)
	messageEditLimit := middleware.NewLimiter(60, time.Minute)
	messageReadLimit := middleware.NewLimiter(300, time.Minute)
	attachmentLimit := middleware.NewLimiter(30, time.Minute)

	wrapUser := func(lim *middleware.Limiter, fn http.HandlerFunc) http.Handler {
		return ipGuard.Wrap(lim.WrapKey(middleware.BearerUserKey, fn))
	}

	mux.Handle("GET /api/v1/groups/{groupId}/search/messages", wrapUser(messageReadLimit, h.SearchGroupMessages))
	mux.Handle("GET /api/v1/groups/{groupId}/search/files", wrapUser(messageReadLimit, h.SearchGroupFiles))
	mux.Handle("GET /api/v1/groups/{groupId}/mentions", wrapUser(messageReadLimit, h.ListGroupMentions))
	mux.Handle("GET /api/v1/groups/{groupId}/mentions/unread-count", wrapUser(messageReadLimit, h.CountGroupMentionsUnread))
	mux.Handle("POST /api/v1/groups/{groupId}/mentions/read", wrapUser(messageLimit, h.MarkGroupMentionsRead))
	mux.Handle("GET /api/v1/groups/{groupId}/channels/{channelId}/messages", wrapUser(messageReadLimit, h.ListChannelMessages))
	mux.Handle("GET /api/v1/groups/{groupId}/channels/{channelId}/messages/{messageId}/seq", wrapUser(messageReadLimit, h.ResolveMessageChannelSeq))
	mux.Handle("GET /api/v1/messages/{messageId}/seq", wrapUser(messageReadLimit, h.ResolveMessageChannelSeqGlobal))
	mux.Handle("POST /api/v1/groups/{groupId}/channels/{channelId}/messages", wrapUser(messageLimit, h.CreateChannelMessage))
	mux.Handle("POST /api/v1/groups/{groupId}/channels/{channelId}/attachments", wrapUser(attachmentLimit, h.UploadChannelAttachment))
	mux.Handle("PATCH /api/v1/groups/{groupId}/channels/{channelId}/messages/{messageId}", wrapUser(messageEditLimit, h.UpdateChannelMessage))
	mux.Handle("DELETE /api/v1/groups/{groupId}/channels/{channelId}/messages/{messageId}", wrapUser(messageEditLimit, h.DeleteChannelMessage))
	mux.Handle("POST /api/v1/groups/{groupId}/channels/{channelId}/messages/{messageId}/reactions", wrapUser(messageEditLimit, h.ToggleMessageReaction))
	mux.Handle("GET /api/v1/groups/{groupId}/channels/{channelId}/pins", wrapUser(messageReadLimit, h.ListPinnedChannelMessages))
	mux.Handle("PUT /api/v1/groups/{groupId}/channels/{channelId}/pins/{messageId}", wrapUser(messageEditLimit, h.PinChannelMessage))
	mux.Handle("DELETE /api/v1/groups/{groupId}/channels/{channelId}/pins/{messageId}", wrapUser(messageEditLimit, h.UnpinChannelMessage))
}
