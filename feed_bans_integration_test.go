package getstream_test

import (
	"context"
	"testing"

	"github.com/GetStream/getstream-go/v8"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestFeedBansIntegration exercises the feed-specific ban surface end to end:
// a feed-scoped moderation ban, QueryFeedBans, target filtering, and unban.
// It follows the same setup/operate/cleanup flow as TestFeedIntegrationSuite
// and needs STREAM_API_KEY / STREAM_API_SECRET via NewClientFromEnvVars.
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
	reason := "integration test feed ban"

	// Setup: both users and the feed the ban applies to.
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
	require.NoError(t, err, "failed to create feed")

	// Best-effort cleanup: lift the ban regardless of how assertions go.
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
