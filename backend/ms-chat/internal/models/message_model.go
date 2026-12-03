package models

import "time"

// MessageReplyPreview is a compact quoted parent message snippet.
type MessageReplyPreview struct {
	ID                string
	AuthorID          string
	AuthorDisplayName string
	BodyPreview       string
}

// MessageReactionSummary aggregates reactions for one emoji on a message.
type MessageReactionSummary struct {
	Emoji       string
	Count       int32
	UserIDs     []string
	ReactedByMe bool
}

// Message is a stored channel message.
type Message struct {
	ID          string
	PublicID    string
	ChannelID   string
	AuthorID    string
	ClientMsgID *string
	ReplyToID   *string
	ChannelSeq  int64
	Body        string
	CreatedAt   time.Time
	EditedAt    *time.Time
	UpdatedAt   time.Time
	DeletedAt   *time.Time
	DeletedBy   *string
	IsPinned    bool
	PinnedAt    *time.Time
	PinnedBy    *string
}

// MessageWithAuthor is a message row joined with author and reply metadata.
type MessageWithAuthor struct {
	Message
	AuthorDisplayName string
	AuthorAvatarURL   string
	ReplyTo           *MessageReplyPreview
	Reactions         []MessageReactionSummary
	MentionedUserIDs  []string
}

// PublicMessage is returned through gRPC and REST.
type PublicMessage struct {
	ID                string
	ChannelSeq        int64
	ClientMsgID       string
	AuthorID          string
	AuthorDisplayName string
	AuthorAvatarURL   string
	Body              string
	CreatedAt         time.Time
	EditedAt          *time.Time
	UpdatedAt         time.Time
	DeletedAt         *time.Time
	IsPinned          bool
	ReplyTo           *MessageReplyPreview
	Reactions         []MessageReactionSummary
	Mine              bool
	MentionedUserIDs  []string
}

// ChannelAccessInfo holds resolved channel ids and effective caller permissions/settings.
type ChannelAccessInfo struct {
	ChannelUUID     string
	UserUUID        string
	Permissions     []string
	ChannelType     string
	SlowmodeSeconds int32
}

// ListChannelMessagesInput lists messages in a channel after access resolution.
type ListChannelMessagesInput struct {
	AccessToken       string
	GroupPublicID     string
	ChannelPublicID   string
	CallerUserID      string
	CallerDisplayName string
	CallerAvatarURL   string
	ResolvedChannelID string
	CallerPermissions []string
	Limit             int
	BeforeChannelSeq  int64
	AfterChannelSeq   int64
	UpdatedAfter      *time.Time
}

// CreateChannelMessageInput creates a message after access resolution.
type CreateChannelMessageInput struct {
	AccessToken       string
	GroupPublicID     string
	ChannelPublicID   string
	CallerUserID      string
	CallerDisplayName string
	CallerAvatarURL   string
	ResolvedChannelID string
	CallerPermissions []string
	ChannelType       string
	IsPrivate         bool
	SlowmodeSeconds   int32
	Body              string
	ReplyToPublicID   string
	ClientMsgID       string
	MentionedUserIDs  []string
}

// UpdateChannelMessageInput edits an existing message body.
type UpdateChannelMessageInput struct {
	AccessToken       string
	GroupPublicID     string
	ChannelPublicID   string
	CallerUserID      string
	CallerDisplayName string
	CallerAvatarURL   string
	ResolvedChannelID string
	MessagePublicID   string
	Body              string
}

// DeleteChannelMessageInput deletes an existing message.
type DeleteChannelMessageInput struct {
	AccessToken       string
	GroupPublicID     string
	ChannelPublicID   string
	CallerUserID      string
	CallerDisplayName string
	CallerAvatarURL   string
	ResolvedChannelID string
	CallerPermissions []string
	MessagePublicID   string
}

// ToggleMessageReactionInput toggles an emoji reaction on a message.
type ToggleMessageReactionInput struct {
	AccessToken       string
	GroupPublicID     string
	ChannelPublicID   string
	CallerUserID      string
	CallerDisplayName string
	CallerAvatarURL   string
	ResolvedChannelID string
	CallerPermissions []string
	MessagePublicID   string
	Emoji             string
}

// SetChannelMessagePinnedInput pins or unpins a message in a channel.
type SetChannelMessagePinnedInput struct {
	AccessToken       string
	GroupPublicID     string
	ChannelPublicID   string
	CallerUserID      string
	CallerDisplayName string
	CallerAvatarURL   string
	ResolvedChannelID string
	CallerPermissions []string
	MessagePublicID   string
	Pinned            bool
}

// ListPinnedChannelMessagesInput lists pinned messages in a channel.
type ListPinnedChannelMessagesInput struct {
	AccessToken       string
	GroupPublicID     string
	ChannelPublicID   string
	CallerUserID      string
	CallerDisplayName string
	CallerAvatarURL   string
	ResolvedChannelID string
	CallerPermissions []string
}

// MessageAttachment is a file or image uploaded to a channel.
type MessageAttachment struct {
	ID          string
	URL         string
	Filename    string
	ContentType string
	SizeBytes   int64
}

// ResolveMessageChannelSeqInput resolves a message public id to its channel_seq after access checks.
type ResolveMessageChannelSeqInput struct {
	AccessToken       string
	GroupPublicID     string
	ChannelPublicID   string
	MessagePublicID   string
	CallerUserID      string
	CallerDisplayName string
	CallerAvatarURL   string
	ResolvedChannelID string
	CallerPermissions []string
}

// MessageChannelSeqResult is the location of a message in channel order.
type MessageChannelSeqResult struct {
	MessagePublicID string
	GroupPublicID   string
	ChannelPublicID string
	ChannelSeq      int64
}

// UploadChannelAttachmentInput uploads a file or image attachment to a channel.
type UploadChannelAttachmentInput struct {
	AccessToken       string
	GroupPublicID     string
	ChannelPublicID   string
	CallerUserID      string
	CallerDisplayName string
	CallerAvatarURL   string
	ResolvedChannelID string
	CallerPermissions []string
	ChannelType       string
	Filename          string
	ContentType       string
	Data              []byte
}

// GetLatestChannelMessagesInput fetches the latest message preview per channel in a group.
type GetLatestChannelMessagesInput struct {
	AccessToken      string
	GroupPublicID    string
	ChannelPublicIDs []string
}

// ChannelLastMessage is the latest message summary for a channel sidebar preview.
type ChannelLastMessage struct {
	ID          string
	ChannelID   string
	SenderID    string
	BodyPreview string
	CreatedAt   time.Time
}
