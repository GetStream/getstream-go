package getstream_test

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/GetStream/getstream-go/v8"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestFeedBansIntegration exercises the feed-specific ban surface end to end:
// a feed-scoped moderation ban, QueryFeedBans, that the banned user cannot
// post an activity, comment, reaction or pin on that feed (while still
// writing to another feed and still reading the banned feed), and that unban
// restores writes.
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
			moderatorID: {ID: moderatorID, Name: getstream.PtrTo("Feed Ban Mod " + moderatorID), Role: getstream.PtrTo("admin")},
			targetID:    {ID: targetID, Name: getstream.PtrTo("Feed Ban Target " + targetID), Role: getstream.PtrTo("user")},
		},
	})
	require.NoError(t, err, "failed to create users")
	t.Cleanup(func() { deleteUsersWithRetry(client, []string{moderatorID, targetID}) })

	_, err = feedsClient.GetOrCreateFeed(ctx, userFeedType, feedID, &getstream.GetOrCreateFeedRequest{
		UserID: &targetID,
	})
	require.NoError(t, err, "failed to create banned feed")

	_, err = feedsClient.GetOrCreateFeed(ctx, userFeedType, otherFeedID, &getstream.GetOrCreateFeedRequest{
		UserID: &targetID,
	})
	require.NoError(t, err, "failed to create other feed")

	// Activity the banned user will try to comment/react/pin. Posted by the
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
		assert.Nil(t, ban.Expires, "a ban without timeout is permanent")
		if ban.CreatedByID != nil {
			assert.Equal(t, moderatorID, *ban.CreatedByID)
		}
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

	t.Run("QueryFeedBansFilterUnknownUserEmpty", func(t *testing.T) {
		resp, err := feedsClient.QueryFeedBans(ctx, userFeedType, feedID, &getstream.QueryFeedBansRequest{
			TargetUserID: getstream.PtrTo("nobody-" + uuid.New().String()),
		})
		require.NoError(t, err)
		assert.Empty(t, resp.Data.Bans)
	})

	t.Run("QueryOnOtherFeedDoesNotListThisBan", func(t *testing.T) {
		resp, err := feedsClient.QueryFeedBans(ctx, userFeedType, otherFeedID, &getstream.QueryFeedBansRequest{
			TargetUserID: getstream.PtrTo(targetID),
		})
		require.NoError(t, err)
		assert.Nil(t, findFeedBan(resp.Data.Bans, targetID))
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

	t.Run("BannedUserCannotAddActivityViaUserToken", func(t *testing.T) {
		userClient := mustUserClient(t, client, targetID)
		_, err := userClient.Feeds().AddActivity(ctx, &getstream.AddActivityRequest{
			Type:  "post",
			Feeds: []string{feedFID},
			Text:  getstream.PtrTo("should be rejected as the user"),
		})
		requireFeedWriteBanned(t, err)
	})

	t.Run("BannedUserCannotAddToBannedAndOtherFeedTogether", func(t *testing.T) {
		_, err := feedsClient.AddActivity(ctx, &getstream.AddActivityRequest{
			Type:   "post",
			Feeds:  []string{feedFID, otherFeedFID},
			Text:   getstream.PtrTo("mixed feeds"),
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

	t.Run("BannedUserCannotAddReaction", func(t *testing.T) {
		_, err := feedsClient.AddActivityReaction(ctx, commentActivityID, &getstream.AddActivityReactionRequest{
			Type:   "like",
			UserID: &targetID,
		})
		requireFeedWriteBanned(t, err)
	})

	t.Run("BannedUserCannotPin", func(t *testing.T) {
		_, err := feedsClient.PinActivity(ctx, userFeedType, feedID, commentActivityID, &getstream.PinActivityRequest{
			UserID: &targetID,
		})
		requireFeedWriteBanned(t, err)
	})

	t.Run("BannedUserCanStillReadFeed", func(t *testing.T) {
		resp, err := feedsClient.GetOrCreateFeed(ctx, userFeedType, feedID, &getstream.GetOrCreateFeedRequest{
			UserID: &targetID,
		})
		require.NoError(t, err, "a feed write-ban must not block reads")
		require.NotNil(t, resp.Data.Feed)
	})

	t.Run("ModeratorCanStillWriteBannedFeed", func(t *testing.T) {
		resp, err := feedsClient.AddActivity(ctx, &getstream.AddActivityRequest{
			Type:   "post",
			Feeds:  []string{feedFID},
			Text:   getstream.PtrTo("moderator still allowed"),
			UserID: &moderatorID,
		})
		require.NoError(t, err)
		require.NotEmpty(t, resp.Data.Activity.ID)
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

	t.Run("UnbanWithoutFeedFidDoesNotLiftFeedBan", func(t *testing.T) {
		_, err := moderation.Unban(ctx, &getstream.UnbanRequest{
			TargetUserID: targetID,
		})
		// App-wide unban must not clear a feed-scoped ban.
		if err != nil {
			t.Logf("unban without feed_fid returned error (ok if API requires a scope): %v", err)
		}

		_, err = feedsClient.AddActivity(ctx, &getstream.AddActivityRequest{
			Type:   "post",
			Feeds:  []string{feedFID},
			Text:   getstream.PtrTo("still banned after unscoped unban"),
			UserID: &targetID,
		})
		requireFeedWriteBanned(t, err)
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

func TestFeedBansPermissionsAndValidation(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("Skipping integration tests in short mode")
	}

	ctx := context.Background()
	client, err := getstream.NewClientFromEnvVars()
	require.NoError(t, err)

	feeds := client.Feeds()
	moderation := client.Moderation()

	adminID := "feed-ban-admin-" + uuid.New().String()
	userID := "feed-ban-user-" + uuid.New().String()
	targetID := "feed-ban-victim-" + uuid.New().String()
	feedID := targetID
	feedFID := userFeedType + ":" + feedID

	_, err = client.UpdateUsers(ctx, &getstream.UpdateUsersRequest{
		Users: map[string]getstream.UserRequest{
			adminID:  {ID: adminID, Name: getstream.PtrTo("Admin " + adminID), Role: getstream.PtrTo("admin")},
			userID:   {ID: userID, Name: getstream.PtrTo("Regular " + userID), Role: getstream.PtrTo("user")},
			targetID: {ID: targetID, Name: getstream.PtrTo("Target " + targetID), Role: getstream.PtrTo("user")},
		},
	})
	require.NoError(t, err)
	t.Cleanup(func() { deleteUsersWithRetry(client, []string{adminID, userID, targetID}) })

	_, err = feeds.GetOrCreateFeed(ctx, userFeedType, feedID, &getstream.GetOrCreateFeedRequest{UserID: &targetID})
	require.NoError(t, err)

	defer func() {
		_, _ = moderation.Unban(ctx, &getstream.UnbanRequest{TargetUserID: targetID, FeedFid: getstream.PtrTo(feedFID)})
	}()

	t.Run("RegularUserTokenCannotBan", func(t *testing.T) {
		userClient := mustUserClient(t, client, userID)
		_, err := userClient.Moderation().Ban(ctx, &getstream.BanRequest{
			TargetUserID: targetID,
			FeedFid:      getstream.PtrTo(feedFID),
			Reason:       getstream.PtrTo("should fail"),
		})
		requireDenied(t, err)
	})

	t.Run("RegularUserTokenCannotQueryFeedBans", func(t *testing.T) {
		userClient := mustUserClient(t, client, userID)
		_, err := userClient.Feeds().QueryFeedBans(ctx, userFeedType, feedID, &getstream.QueryFeedBansRequest{})
		requireDenied(t, err)
	})

	t.Run("TargetUserTokenCannotQueryOwnFeedBans", func(t *testing.T) {
		userClient := mustUserClient(t, client, targetID)
		_, err := userClient.Feeds().QueryFeedBans(ctx, userFeedType, feedID, &getstream.QueryFeedBansRequest{})
		requireDenied(t, err)
	})

	t.Run("RegularUserTokenCannotUnban", func(t *testing.T) {
		userClient := mustUserClient(t, client, userID)
		_, err := userClient.Moderation().Unban(ctx, &getstream.UnbanRequest{
			TargetUserID: targetID,
			FeedFid:      getstream.PtrTo(feedFID),
		})
		requireDenied(t, err)
	})

	t.Run("AdminUserTokenCanBanAndQuery", func(t *testing.T) {
		adminClient := mustUserClient(t, client, adminID)
		_, err := adminClient.Moderation().Ban(ctx, &getstream.BanRequest{
			TargetUserID: targetID,
			FeedFid:      getstream.PtrTo(feedFID),
			Reason:       getstream.PtrTo("admin user-token ban"),
		})
		require.NoError(t, err, "admin role with a user token should be allowed to ban")

		resp, err := adminClient.Feeds().QueryFeedBans(ctx, userFeedType, feedID, &getstream.QueryFeedBansRequest{
			TargetUserID: getstream.PtrTo(targetID),
		})
		require.NoError(t, err)
		require.NotNil(t, findFeedBan(resp.Data.Bans, targetID))

		_, err = adminClient.Moderation().Unban(ctx, &getstream.UnbanRequest{
			TargetUserID: targetID,
			FeedFid:      getstream.PtrTo(feedFID),
		})
		require.NoError(t, err)
	})

	t.Run("BanRejectsFeedFidPlusChannelCid", func(t *testing.T) {
		_, err := moderation.Ban(ctx, &getstream.BanRequest{
			TargetUserID: targetID,
			FeedFid:      getstream.PtrTo(feedFID),
			ChannelCid:   getstream.PtrTo("messaging:general"),
			BannedByID:   getstream.PtrTo(adminID),
		})
		require.Error(t, err)
		requireStreamStatus(t, err, 400)
	})

	t.Run("BanRejectsFeedFidPlusShadow", func(t *testing.T) {
		_, err := moderation.Ban(ctx, &getstream.BanRequest{
			TargetUserID: targetID,
			FeedFid:      getstream.PtrTo(feedFID),
			Shadow:       getstream.PtrTo(true),
			BannedByID:   getstream.PtrTo(adminID),
		})
		require.Error(t, err)
		requireStreamStatus(t, err, 400)
	})

	t.Run("BanRejectsFeedFidPlusIpBan", func(t *testing.T) {
		_, err := moderation.Ban(ctx, &getstream.BanRequest{
			TargetUserID: targetID,
			FeedFid:      getstream.PtrTo(feedFID),
			IpBan:        getstream.PtrTo(true),
			BannedByID:   getstream.PtrTo(adminID),
		})
		require.Error(t, err)
		requireStreamStatus(t, err, 400)
	})

	t.Run("BanRejectsInvalidFeedFid", func(t *testing.T) {
		_, err := moderation.Ban(ctx, &getstream.BanRequest{
			TargetUserID: targetID,
			FeedFid:      getstream.PtrTo("not-a-fid"),
			BannedByID:   getstream.PtrTo(adminID),
		})
		require.Error(t, err)
		requireStreamStatus(t, err, 400)
	})

	t.Run("TimeoutBanSetsExpires", func(t *testing.T) {
		_, err := moderation.Ban(ctx, &getstream.BanRequest{
			TargetUserID: targetID,
			FeedFid:      getstream.PtrTo(feedFID),
			BannedByID:   getstream.PtrTo(adminID),
			Timeout:      getstream.PtrTo(60),
			Reason:       getstream.PtrTo("timed"),
		})
		require.NoError(t, err)

		resp, err := feeds.QueryFeedBans(ctx, userFeedType, feedID, &getstream.QueryFeedBansRequest{
			TargetUserID: getstream.PtrTo(targetID),
		})
		require.NoError(t, err)
		ban := findFeedBan(resp.Data.Bans, targetID)
		require.NotNil(t, ban)
		require.NotNil(t, ban.Expires, "timeout ban must have expires")

		_, err = moderation.Unban(ctx, &getstream.UnbanRequest{
			TargetUserID: targetID,
			FeedFid:      getstream.PtrTo(feedFID),
		})
		require.NoError(t, err)
	})

	t.Run("DoubleBanIsIdempotentOrSucceeds", func(t *testing.T) {
		req := &getstream.BanRequest{
			TargetUserID: targetID,
			FeedFid:      getstream.PtrTo(feedFID),
			BannedByID:   getstream.PtrTo(adminID),
			Reason:       getstream.PtrTo("once"),
		}
		_, err := moderation.Ban(ctx, req)
		require.NoError(t, err)
		_, err = moderation.Ban(ctx, req)
		require.NoError(t, err, "banning an already feed-banned user should not 500")

		_, err = moderation.Unban(ctx, &getstream.UnbanRequest{
			TargetUserID: targetID,
			FeedFid:      getstream.PtrTo(feedFID),
		})
		require.NoError(t, err)
	})
}

func mustUserClient(t *testing.T, server *getstream.Stream, userID string) *getstream.Stream {
	t.Helper()
	token, err := server.CreateToken(userID)
	require.NoError(t, err)
	client, err := getstream.NewClient(
		os.Getenv(getstream.EnvStreamApiKey),
		os.Getenv(getstream.EnvStreamApiSecret),
		getstream.WithAuthToken(token),
	)
	require.NoError(t, err)
	return client
}

func requireFeedWriteBanned(t *testing.T, err error) {
	t.Helper()
	require.Error(t, err)
	var se *getstream.StreamError
	require.True(t, errors.As(err, &se), "expected StreamError, got %T: %v", err, err)
	assert.Contains(t, se.Message, "banned from writing to this feed")
	if se.StatusCode != 0 {
		assert.Equal(t, 403, se.StatusCode)
	}
}

func requireDenied(t *testing.T, err error) {
	t.Helper()
	require.Error(t, err, "expected a permission error")
	var se *getstream.StreamError
	if errors.As(err, &se) && se.StatusCode != 0 {
		assert.True(t, se.StatusCode == 403 || se.StatusCode == 401, "got status %d: %s", se.StatusCode, se.Message)
	}
}

func requireStreamStatus(t *testing.T, err error, status int) {
	t.Helper()
	var se *getstream.StreamError
	require.True(t, errors.As(err, &se), "expected StreamError, got %T: %v", err, err)
	if se.StatusCode != 0 {
		assert.Equal(t, status, se.StatusCode, se.Message)
	}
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
