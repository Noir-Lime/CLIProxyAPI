package common

// InlineChatToolMediaKey asks Chat request translators to keep media on its
// originating tool result. Copilot then emits its own per-image user messages.
type InlineChatToolMediaKey struct{}

// OmitChatToolImagesKey carries the selected Chat model's explicit text-only
// policy so each image can be replaced on its own tool before media relay.
type OmitChatToolImagesKey struct{}

const ChatToolImageOmitted = "[image omitted: unsupported by upstream]"
