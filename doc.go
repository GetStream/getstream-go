// Package getstream is the official Go server-side SDK for Stream's Chat, Video,
// Activity Feeds and Moderation APIs.
//
// Create one client with [NewClient] and reuse it. Each product has its own
// sub-client: [Stream.Chat], [Stream.Video], [Stream.Feeds] and [Stream.Moderation].
//
// Moderation is a standalone product. [ModerationClient.Check] moderates text,
// images, audio and video from any app, and does not need Stream Chat.
//
// Docs: https://getstream.io/chat/docs/go-golang/, https://getstream.io/video/docs/api/,
// https://getstream.io/activity-feeds/docs/go-golang/ and https://getstream.io/moderation/docs/go-golang/.
package getstream
