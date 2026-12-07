package getstream_test

import (
	"context"
	"errors"
	"testing"

	"github.com/GetStream/getstream-go/v8"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestFeedBansIntegration exercises the feed-specific ban surface end to end:
// a feed-scoped moderation ban, QueryFeedBans, that the banned user cannot
// post an activity or comment on that feed (while still writing to another
// feed), and that unban restores writes.
// Needs STREAM_API_KEY / STREAM_API_SECRET via NewClientFromEnvVars.
func TestFeedBansIntegration(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("Skipping integration tests in short mode")
	}

	ctx := context.Background()

	client, err := getstream.NewClientFromEnvVars()
	require.NoError(t, err, "Failed to create client")

	feedsClient := client.Feeds()
	moderation := client.Moderation()

	moderatorID := "feed-ban-mod-" + uuid.New().String()
	targetID := "feed-ban-target-" + uuid.New().String()
	// The ban is scoped to a single user feed. feed_fid is "group:id" — here
	// the feed group is the user feed type and the id is the target user's id.
	feedID := targetID
	feedFID := userFeedType + ":" + feedID
	otherFeedID := "other-" + uuid.New().String()
	otherFeedFID := userFeedType + ":" + otherFeedID
	reason := "integration test feed ban"
	var commentActivityID string

	_, err = client.UpdateUsers(ctx, &getstream.UpdateUsersRequest{
		Users: map[string]getstream.UserRequest{
			moderatorID: {ID: moderatorID, Name: getstream.PtrTo("Feed Ban Mod"), Role: getstream.PtrTo("admin")},
			targetID:    {ID: targetID, Name: getstream.PtrTo("Feed Ban Target"), Role: getstream.PtrTo("user")},
		},
	})
	require.NoError(t, err, "failed to create users")

	_, err = feedsClient.GetOrCreateFeed(ctx, userFeedType, feedID, &getstream.GetOrCreateFeedRequest{
		UserID: &targetID,
	})
	require.NoError(t, err, "failed to create banned feed")

	_, err = feedsClient.GetOrCreateFeed(ctx, userFeedType, otherFeedID, &getstream.GetOrCreateFeedRequest{
		UserID: &targetID,
	})
	require.NoError(t, err, "failed to create other feed")

	// Activity the banned user will try to comment on. Posted by the
	// moderator so it exists independently of the target's write ban.
	activityResp, err := feedsClient.AddActivity(ctx, &getstream.AddActivityRequest{
		Type:   "post",
		Feeds:  []string{feedFID},
		Text:   getstream.PtrTo("activity to comment on"),
		UserID: &moderatorID,
	})
	require.NoError(t, err, "moderator should be able to post on the feed")
	require.NotNil(t, activityResp.Data.Activity)
	commentActivityID = activityResp.Data.Activity.ID

	defer func() {
		_, _ = moderation.Unban(ctx, &getstream.UnbanRequest{
			TargetUserID: targetID,
			FeedFid:      getstream.PtrTo(feedFID),
		})
	}()

	t.Run("BanUserFromFeed", func(t *testing.T) {
		_, err := moderation.Ban(ctx, &getstream.BanRequest{
			TargetUserID: targetID,
			FeedFid:      getstream.PtrTo(feedFID),
			BannedByID:   getstream.PtrTo(moderatorID),
			Reason:       getstream.PtrTo(reason),
		})
		require.NoError(t, err, "feed-scoped ban should succeed")
	})

	t.Run("QueryFeedBansReturnsTheBan", func(t *testing.T) {
		resp, err := feedsClient.QueryFeedBans(ctx, userFeedType, feedID, &getstream.QueryFeedBansRequest{
			Limit: getstream.PtrTo(100),
		})
		require.NoError(t, err, "QueryFeedBans should succeed")
		require.NotNil(t, resp)

		ban := findFeedBan(resp.Data.Bans, targetID)
		require.NotNil(t, ban, "expected a ban for the target user in the feed")
		assert.Equal(t, targetID, ban.TargetUserID)
		assert.Equal(t, feedFID, ban.FeedFid)
		assert.Equal(t, reason, ban.Reason)
	})

	t.Run("QueryFeedBansFilterByTarget", func(t *testing.T) {
		resp, err := feedsClient.QueryFeedBans(ctx, userFeedType, feedID, &getstream.QueryFeedBansRequest{
			TargetUserID: getstream.PtrTo(targetID),
		})
		require.NoError(t, err)
		require.NotEmpty(t, resp.Data.Bans, "filtering by the banned target should return the ban")
		for _, b := range resp.Data.Bans {
			assert.Equal(t, targetID, b.TargetUserID, "every returned ban should match the target filter")
		}
	})

	t.Run("BannedUserCannotAddActivity", func(t *testing.T) {
		_, err := feedsClient.AddActivity(ctx, &getstream.AddActivityRequest{
			Type:   "post",
			Feeds:  []string{feedFID},
			Text:   getstream.PtrTo("should be rejected"),
			UserID: &targetID,
		})
		requireFeedWriteBanned(t, err)
	})

	t.Run("BannedUserCannotAddComment", func(t *testing.T) {
		_, err := feedsClient.AddComment(ctx, &getstream.AddCommentRequest{
			Comment:    getstream.PtrTo("should be rejected"),
			ObjectID:   &commentActivityID,
			ObjectType: getstream.PtrTo("activity"),
			UserID:     &targetID,
		})
		requireFeedWriteBanned(t, err)
	})

	t.Run("BanIsFeedScoped", func(t *testing.T) {
		resp, err := feedsClient.AddActivity(ctx, &getstream.AddActivityRequest{
			Type:   "post",
			Feeds:  []string{otherFeedFID},
			Text:   getstream.PtrTo("allowed on a different feed"),
			UserID: &targetID,
		})
		require.NoError(t, err, "a feed ban must not block writes to a different feed")
		require.NotEmpty(t, resp.Data.Activity.ID)
	})

	t.Run("UnbanRemovesTheBan", func(t *testing.T) {
		_, err := moderation.Unban(ctx, &getstream.UnbanRequest{
			TargetUserID: targetID,
			FeedFid:      getstream.PtrTo(feedFID),
		})
		require.NoError(t, err, "unban should succeed")

		resp, err := feedsClient.QueryFeedBans(ctx, userFeedType, feedID, &getstream.QueryFeedBansRequest{
			TargetUserID: getstream.PtrTo(targetID),
		})
		require.NoError(t, err)
		assert.Nil(t, findFeedBan(resp.Data.Bans, targetID),
			"the active (non-expired) ban should be gone after unban")
	})

	t.Run("AfterUnbanWritesWorkAgain", func(t *testing.T) {
		activityResp, err := feedsClient.AddActivity(ctx, &getstream.AddActivityRequest{
			Type:   "post",
			Feeds:  []string{feedFID},
			Text:   getstream.PtrTo("allowed after unban"),
			UserID: &targetID,
		})
		require.NoError(t, err, "target should be able to post after unban")
		require.NotEmpty(t, activityResp.Data.Activity.ID)

		_, err = feedsClient.AddComment(ctx, &getstream.AddCommentRequest{
			Comment:    getstream.PtrTo("allowed after unban"),
			ObjectID:   &commentActivityID,
			ObjectType: getstream.PtrTo("activity"),
			UserID:     &targetID,
		})
		require.NoError(t, err, "target should be able to comment after unban")
	})
}

func requireFeedWriteBanned(t *testing.T, err error) {
	t.Helper()
	require.Error(t, err)
	var se *getstream.StreamError
	require.True(t, errors.As(err, &se), "expected StreamError, got %T: %v", err, err)
	assert.Contains(t, se.Message, "banned from writing to this feed")
}

// findFeedBan returns the ban for the given target user id, or nil.
func findFeedBan(bans []getstream.FeedBanResponse, targetID string) *getstream.FeedBanResponse {
	for i := range bans {
		if bans[i].TargetUserID == targetID {
			return &bans[i]
		}
	}
	return nil
}
