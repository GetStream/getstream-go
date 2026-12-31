# Changelog

All notable changes to this project will be documented in this file. Releases are automated by [release-please](https://github.com/googleapis/release-please); see [Conventional Commits](https://www.conventionalcommits.org/) for commit guidelines.

## [8.9.0](https://github.com/GetStream/getstream-go/compare/v8.8.0...v8.9.0) (2026-12-31)


### Features

* add ai_moderation_enabled to AppResponseFields ([668f0d2](https://github.com/GetStream/getstream-go/commit/668f0d2e8064922c2d379916adbf93866c407179))
* add confidence_level, detection_assessments, investigation, next_steps, original_visibility, recommended_visibility to AgentReviewResponse ([a4e4af9](https://github.com/GetStream/getstream-go/commit/a4e4af9c2566802b598efa085a6b7b96dc4ccc02))
* add confidence_level, detection_assessments, next_steps, original_visibility, recommended_visibility to AgentReviewSummaryResponse ([a4e4af9](https://github.com/GetStream/getstream-go/commit/a4e4af9c2566802b598efa085a6b7b96dc4ccc02))
* add daily, stats_pending to GetAgentReviewStatusResponse ([3d9db80](https://github.com/GetStream/getstream-go/commit/3d9db809bf3db608c4265215789c06f58b240447))
* add delivery to CallSettingsRequest ([3c94a71](https://github.com/GetStream/getstream-go/commit/3c94a71da7148ba324976143a7d1d5cb62fbe1ec))
* add delivery to CallSettingsResponse ([3c94a71](https://github.com/GetStream/getstream-go/commit/3c94a71da7148ba324976143a7d1d5cb62fbe1ec))
* add edit_activity, edit_comment to SubmitActionRequest ([681dcba](https://github.com/GetStream/getstream-go/commit/681dcba1b93fe4c9ca784bc767c406426e7af5ee))
* add feed_groups to EventHook ([95a0a93](https://github.com/GetStream/getstream-go/commit/95a0a932b10786e695ac74e5dd2fdb1851d467bc))
* add force_moderation to UpdateMessagePartialRequest ([668f0d2](https://github.com/GetStream/getstream-go/commit/668f0d2e8064922c2d379916adbf93866c407179))
* add force_moderation to UpdateMessageRequest ([668f0d2](https://github.com/GetStream/getstream-go/commit/668f0d2e8064922c2d379916adbf93866c407179))
* add image_checks to CheckResponse ([b28d62f](https://github.com/GetStream/getstream-go/commit/b28d62fb5877b95b2179da9b53294d1acdc38715))
* add image_checks to ModerationCheckCompletedEvent ([b28d62f](https://github.com/GetStream/getstream-go/commit/b28d62fb5877b95b2179da9b53294d1acdc38715))
* add include_visible_activity_count to EnrichmentOptions ([b0d5d14](https://github.com/GetStream/getstream-go/commit/b0d5d14fd02f01a1bb580571f109e06ccbe8b0dc))
* add include_visible_activity_count, user_id to GetFeedCounts ([b0d5d14](https://github.com/GetStream/getstream-go/commit/b0d5d14fd02f01a1bb580571f109e06ccbe8b0dc))
* add llm_config to AIImageConfig ([b28d62f](https://github.com/GetStream/getstream-go/commit/b28d62fb5877b95b2179da9b53294d1acdc38715))
* add llm_config to AIVideoConfig ([e1d3a29](https://github.com/GetStream/getstream-go/commit/e1d3a29949461ad07c1036534854876ba2181f3f))
* add llm_config to AIVideoConfigRequest ([e1d3a29](https://github.com/GetStream/getstream-go/commit/e1d3a29949461ad07c1036534854876ba2181f3f))
* add llm_config to AIVideoConfigResponse ([e1d3a29](https://github.com/GetStream/getstream-go/commit/e1d3a29949461ad07c1036534854876ba2181f3f))
* add matched_terms to SearchResult ([b830f90](https://github.com/GetStream/getstream-go/commit/b830f90db2bfe6b4fb348528bad5d6d47e329f07))
* add nora_manual_review_filter to FilterConfigResponse ([b28d62f](https://github.com/GetStream/getstream-go/commit/b28d62fb5877b95b2179da9b53294d1acdc38715))
* add promote_on_last_moderator_leave to ChannelConfig ([25569b3](https://github.com/GetStream/getstream-go/commit/25569b356889049bf53262afc5c3183048710801))
* add promote_on_last_moderator_leave to ChannelConfigWithInfo ([25569b3](https://github.com/GetStream/getstream-go/commit/25569b356889049bf53262afc5c3183048710801))
* add promote_on_last_moderator_leave to ChannelTypeConfig ([25569b3](https://github.com/GetStream/getstream-go/commit/25569b356889049bf53262afc5c3183048710801))
* add promote_on_last_moderator_leave to CreateChannelTypeRequest ([25569b3](https://github.com/GetStream/getstream-go/commit/25569b356889049bf53262afc5c3183048710801))
* add promote_on_last_moderator_leave to CreateChannelTypeResponse ([25569b3](https://github.com/GetStream/getstream-go/commit/25569b356889049bf53262afc5c3183048710801))
* add promote_on_last_moderator_leave to GetChannelTypeResponse ([25569b3](https://github.com/GetStream/getstream-go/commit/25569b356889049bf53262afc5c3183048710801))
* add promote_on_last_moderator_leave to UpdateChannelTypeRequest ([25569b3](https://github.com/GetStream/getstream-go/commit/25569b356889049bf53262afc5c3183048710801))
* add promote_on_last_moderator_leave to UpdateChannelTypeResponse ([25569b3](https://github.com/GetStream/getstream-go/commit/25569b356889049bf53262afc5c3183048710801))
* add skip_notification to SetRetentionPolicyRequest ([e1d3a29](https://github.com/GetStream/getstream-go/commit/e1d3a29949461ad07c1036534854876ba2181f3f))
* add split_message_params to RuleBuilderCondition ([3d9db80](https://github.com/GetStream/getstream-go/commit/3d9db809bf3db608c4265215789c06f58b240447))
* add visible_activity_count to FeedResponse ([b0d5d14](https://github.com/GetStream/getstream-go/commit/b0d5d14fd02f01a1bb580571f109e06ccbe8b0dc))
* add visible_activity_count to FeedSuggestionResponse ([b0d5d14](https://github.com/GetStream/getstream-go/commit/b0d5d14fd02f01a1bb580571f109e06ccbe8b0dc))
* add visible_activity_count to GetFeedCountsResponse ([b0d5d14](https://github.com/GetStream/getstream-go/commit/b0d5d14fd02f01a1bb580571f109e06ccbe8b0dc))

## [8.8.0](https://github.com/GetStream/getstream-go/compare/v8.7.0...v8.8.0) (2026-12-21)


### Features

* add call_types to GetDailyDigestResponse ([706537f](https://github.com/GetStream/getstream-go/commit/706537f320415b2308e27d65e015d80c7a388946))
* add content_sha256 to NoraEvidenceItem ([cee2833](https://github.com/GetStream/getstream-go/commit/cee2833c9641f41dee7072d10cac7db54f1dd1b0))
* add GetCallTypeSessionCounts ([a0be43c](https://github.com/GetStream/getstream-go/commit/a0be43cf9c8eb66a2874e0f1e7fb782592fa2511))
* add include_viewer_hidden to ActivityFilterConfig ([736caeb](https://github.com/GetStream/getstream-go/commit/736caeb7834930003d01d1ee7752b352e9d63ec6))
* add joined_at to RingTargetResponse ([c36d977](https://github.com/GetStream/getstream-go/commit/c36d977904650f6b9af713ca6a19eddc960119eb))
* add model to CallTranscription ([a0be43c](https://github.com/GetStream/getstream-go/commit/a0be43cf9c8eb66a2874e0f1e7fb782592fa2511))
* add next, pagination, prev to QueryChannelsRequest ([4a9158d](https://github.com/GetStream/getstream-go/commit/4a9158d9c96556996d18a46826b9b6e499763d61))
* add next, prev to QueryChannelsResponse ([4a9158d](https://github.com/GetStream/getstream-go/commit/4a9158d9c96556996d18a46826b9b6e499763d61))
* add ring_id to GetOrCreateCallResponse ([c36d977](https://github.com/GetStream/getstream-go/commit/c36d977904650f6b9af713ca6a19eddc960119eb))
* add transcoding to CallSettingsRequest ([c36d977](https://github.com/GetStream/getstream-go/commit/c36d977904650f6b9af713ca6a19eddc960119eb))
* add transcoding to CallSettingsResponse ([c36d977](https://github.com/GetStream/getstream-go/commit/c36d977904650f6b9af713ca6a19eddc960119eb))
* add video_daily_digest_call_types, video_daily_digest_enabled to AppResponseFields ([706537f](https://github.com/GetStream/getstream-go/commit/706537f320415b2308e27d65e015d80c7a388946))
* add video_daily_digest_call_types, video_daily_digest_enabled to UpdateAppRequest ([706537f](https://github.com/GetStream/getstream-go/commit/706537f320415b2308e27d65e015d80c7a388946))

## [8.7.0](https://github.com/GetStream/getstream-go/compare/v8.6.0...v8.7.0) (2026-12-16)


### Features

* add agent_review to LabelResultResponse ([9283d36](https://github.com/GetStream/getstream-go/commit/9283d36415e72fd95852015f1fbaaba53dcfd362))
* add BulkDismissNoraInsights ([9283d36](https://github.com/GetStream/getstream-go/commit/9283d36415e72fd95852015f1fbaaba53dcfd362))
* add clean, failed, false_positive, missed_harm, possible_false_negatives, review_agreement, skipped, tasks, uncertain, violation to GetAgentReviewStatusResponse ([9283d36](https://github.com/GetStream/getstream-go/commit/9283d36415e72fd95852015f1fbaaba53dcfd362))
* add collection_refs to DraftPayloadResponse ([3b18641](https://github.com/GetStream/getstream-go/commit/3b1864184496aae4f534662d91e3d5884d2f30a5))
* add collection_refs to MessageRequest ([3b18641](https://github.com/GetStream/getstream-go/commit/3b1864184496aae4f534662d91e3d5884d2f30a5))
* add collection_refs to ScheduledMessageContentResponse ([3b18641](https://github.com/GetStream/getstream-go/commit/3b1864184496aae4f534662d91e3d5884d2f30a5))
* add collection_refs, collections to ChatMessageResponse ([3b18641](https://github.com/GetStream/getstream-go/commit/3b1864184496aae4f534662d91e3d5884d2f30a5))
* add collection_refs, collections to MessageResponse ([3b18641](https://github.com/GetStream/getstream-go/commit/3b1864184496aae4f534662d91e3d5884d2f30a5))
* add collection_refs, collections to MessageWithChannelResponse ([3b18641](https://github.com/GetStream/getstream-go/commit/3b1864184496aae4f534662d91e3d5884d2f30a5))
* add collection_refs, collections to SearchResultMessage ([3b18641](https://github.com/GetStream/getstream-go/commit/3b1864184496aae4f534662d91e3d5884d2f30a5))
* add config, daily_limit, insights_available, policies, tasks to AgentReviewSettingsPayload ([9283d36](https://github.com/GetStream/getstream-go/commit/9283d36415e72fd95852015f1fbaaba53dcfd362))
* add DismissNoraInsight ([9283d36](https://github.com/GetStream/getstream-go/commit/9283d36415e72fd95852015f1fbaaba53dcfd362))
* add estimated_listening_quality, estimated_mouth_to_ear_ms, listening_no_audio_seconds, listening_streams to CallStatsParticipantSession ([e0818e5](https://github.com/GetStream/getstream-go/commit/e0818e5bbfff88b0d2ef81d2933e49676a2b46b2))
* add estimated_listening_quality, listening_quality_below_fair_pct, listening_quality_below_fair_users, listening_quality_users to CallStatsParticipantCounts ([e0818e5](https://github.com/GetStream/getstream-go/commit/e0818e5bbfff88b0d2ef81d2933e49676a2b46b2))
* add ExportMessages ([a52bafc](https://github.com/GetStream/getstream-go/commit/a52bafc6275e613a74e675230141279bacd330cc))
* add follow_recording to HLSSettings ([1a293a3](https://github.com/GetStream/getstream-go/commit/1a293a357e376a09751de583bf999b7a0ab191e2))
* add follow_recording to HLSSettingsRequest ([1a293a3](https://github.com/GetStream/getstream-go/commit/1a293a357e376a09751de583bf999b7a0ab191e2))
* add follow_recording to HLSSettingsResponse ([1a293a3](https://github.com/GetStream/getstream-go/commit/1a293a357e376a09751de583bf999b7a0ab191e2))
* add full_context, moderator_agreement, moderator_verdict_agreement, outcome, skip_details, skip_reason, verdict to AgentReviewSummaryResponse ([9283d36](https://github.com/GetStream/getstream-go/commit/9283d36415e72fd95852015f1fbaaba53dcfd362))
* add full_context, moderator_agreement, moderator_verdict_agreement, outcome, skip_details, verdict to AgentReviewResponse ([9283d36](https://github.com/GetStream/getstream-go/commit/9283d36415e72fd95852015f1fbaaba53dcfd362))
* add MarkNoraInsightApplied ([9283d36](https://github.com/GetStream/getstream-go/commit/9283d36415e72fd95852015f1fbaaba53dcfd362))
* add nora_verdict to AgentFeedbackResponse ([9283d36](https://github.com/GetStream/getstream-go/commit/9283d36415e72fd95852015f1fbaaba53dcfd362))
* add nora_verdict to SubmitAgentFeedbackResponse ([9283d36](https://github.com/GetStream/getstream-go/commit/9283d36415e72fd95852015f1fbaaba53dcfd362))
* add QueryNoraInsights ([9283d36](https://github.com/GetStream/getstream-go/commit/9283d36415e72fd95852015f1fbaaba53dcfd362))
* add reason to Unban ([3b18641](https://github.com/GetStream/getstream-go/commit/3b1864184496aae4f534662d91e3d5884d2f30a5))
* add review_context to ModerationFlagResponse ([9283d36](https://github.com/GetStream/getstream-go/commit/9283d36415e72fd95852015f1fbaaba53dcfd362))
* add unless_read to DeleteMessage ([1a293a3](https://github.com/GetStream/getstream-go/commit/1a293a357e376a09751de583bf999b7a0ab191e2))
* add webhook event AsyncExportMessagesSuccessEvent ([a52bafc](https://github.com/GetStream/getstream-go/commit/a52bafc6275e613a74e675230141279bacd330cc))
* add webhook event NoraInsightEvent ([9283d36](https://github.com/GetStream/getstream-go/commit/9283d36415e72fd95852015f1fbaaba53dcfd362))

## [8.6.0](https://github.com/GetStream/getstream-go/compare/v8.5.0...v8.6.0) (2026-12-14)


### Features

* add activity_copy_after to FollowRequest ([2b27b41](https://github.com/GetStream/getstream-go/commit/2b27b4181b73a4366e3a2a4a0c1b0e4973795637))
* add channel_types to EventHook ([381ce46](https://github.com/GetStream/getstream-go/commit/381ce46816e7c562ea9d1ecdd13322929c23271a))
* add channels_match_member_names, messages_include_members to SearchAllRequest ([381ce46](https://github.com/GetStream/getstream-go/commit/381ce46816e7c562ea9d1ecdd13322929c23271a))
* add cq_affected_by, cq_network_score to CallStatsParticipantSession ([e34bba5](https://github.com/GetStream/getstream-go/commit/e34bba5c4524817a7185f6d8c1d6cd772a57cee8))
* add cq_affected_by, cq_network_score, cq_stable_pct to CallStatsParticipantCounts ([e34bba5](https://github.com/GetStream/getstream-go/commit/e34bba5c4524817a7185f6d8c1d6cd772a57cee8))
* add cq_grade to CallStatsParticipantCounts ([72fff52](https://github.com/GetStream/getstream-go/commit/72fff5212471ada46cf71e52156a4cb5a03341c8))
* add cq_grade to CallStatsParticipantSession ([72fff52](https://github.com/GetStream/getstream-go/commit/72fff5212471ada46cf71e52156a4cb5a03341c8))
* add delivery_incident_windows, source_incident_windows, unstable_viewers_by_cause to BroadcastDailyRollup ([e34bba5](https://github.com/GetStream/getstream-go/commit/e34bba5c4524817a7185f6d8c1d6cd772a57cee8))
* add delivery_incidents, grade_shares_by_connection_pct, grade_shares_by_watch_time_pct, source_incidents to Quality ([e34bba5](https://github.com/GetStream/getstream-go/commit/e34bba5c4524817a7185f6d8c1d6cd772a57cee8))
* add failed_join_attempts, users_failed_to_join to CallStatsParticipantCounts ([1db5355](https://github.com/GetStream/getstream-go/commit/1db5355084d08669bb0ed589391f4a6749b9f382))
* add hidden_ranges to ChannelRewoundEvent ([822e0a3](https://github.com/GetStream/getstream-go/commit/822e0a3c5c3f290f10f0cdc527c6ce64140baf1b))
* add id_type to CreateDeviceRequest ([1db5355](https://github.com/GetStream/getstream-go/commit/1db5355084d08669bb0ed589391f4a6749b9f382))
* add id_type to DeviceResponse ([1db5355](https://github.com/GetStream/getstream-go/commit/1db5355084d08669bb0ed589391f4a6749b9f382))
* add message to TranscribeMessageResponse ([d19e1e2](https://github.com/GetStream/getstream-go/commit/d19e1e2d57f859b2f825938ddf130268512eeed9))
* add old_messages_channel_type_rules to GetRetentionPolicyResponse ([822e0a3](https://github.com/GetStream/getstream-go/commit/822e0a3c5c3f290f10f0cdc527c6ce64140baf1b))
* add quality_grade to CallStatsReportSummaryResponse ([72fff52](https://github.com/GetStream/getstream-go/commit/72fff5212471ada46cf71e52156a4cb5a03341c8))
* add received_resolution to BroadcastDailyRollup ([10d4a0e](https://github.com/GetStream/getstream-go/commit/10d4a0e4cb91adb963a966cc9eed2827e07b34aa))
* add received_resolution to BroadcastDigest ([10d4a0e](https://github.com/GetStream/getstream-go/commit/10d4a0e4cb91adb963a966cc9eed2827e07b34aa))
* add RefreshGuest ([822e0a3](https://github.com/GetStream/getstream-go/commit/822e0a3c5c3f290f10f0cdc527c6ce64140baf1b))
* add scheme to QualityScoreReport ([72fff52](https://github.com/GetStream/getstream-go/commit/72fff5212471ada46cf71e52156a4cb5a03341c8))
* add unstable_pct to BroadcastSegment ([e34bba5](https://github.com/GetStream/getstream-go/commit/e34bba5c4524817a7185f6d8c1d6cd772a57cee8))
* add unstable_pct to DeliveryZoneSegment ([e34bba5](https://github.com/GetStream/getstream-go/commit/e34bba5c4524817a7185f6d8c1d6cd772a57cee8))
* add unstable_pct to TopBroadcast ([e34bba5](https://github.com/GetStream/getstream-go/commit/e34bba5c4524817a7185f6d8c1d6cd772a57cee8))
* add unstable_tail to BroadcastDigest ([e34bba5](https://github.com/GetStream/getstream-go/commit/e34bba5c4524817a7185f6d8c1d6cd772a57cee8))
* add user_id to DeleteActivity ([1db5355](https://github.com/GetStream/getstream-go/commit/1db5355084d08669bb0ed589391f4a6749b9f382))
* add user_id to DeleteComment ([1db5355](https://github.com/GetStream/getstream-go/commit/1db5355084d08669bb0ed589391f4a6749b9f382))
* add validation_errors to GetImportV2TaskResponse ([2f260fe](https://github.com/GetStream/getstream-go/commit/2f260fe78207e4139df1bcf44d7c95242e958013))
* add validation_errors to ImportV2TaskItem ([2f260fe](https://github.com/GetStream/getstream-go/commit/2f260fe78207e4139df1bcf44d7c95242e958013))
* add video to EncodingProfile ([e34bba5](https://github.com/GetStream/getstream-go/commit/e34bba5c4524817a7185f6d8c1d6cd772a57cee8))
* add webhook event RetentionChannelsDeletedEvent ([822e0a3](https://github.com/GetStream/getstream-go/commit/822e0a3c5c3f290f10f0cdc527c6ce64140baf1b))


### Bug Fixes

* add the missing bytes import to client.go ([#331](https://github.com/GetStream/getstream-go/issues/331)) ([50bb872](https://github.com/GetStream/getstream-go/commit/50bb872f992a0a50bffb0aed68d15210528903bf))
* **security:** cap response body reads with ErrResponseTooLarge ([#273](https://github.com/GetStream/getstream-go/issues/273)) ([4f05be7](https://github.com/GetStream/getstream-go/commit/4f05be721165f9600952b371cb325c4c66cda058))
* **security:** custom claims cannot override the user ID in user tokens ([#275](https://github.com/GetStream/getstream-go/issues/275)) ([e05a814](https://github.com/GetStream/getstream-go/commit/e05a8148fb2fd6dcb9bb5580a814f3492a3cbee2))
* **security:** never mint a non-expiring token for an explicit expiration ([#277](https://github.com/GetStream/getstream-go/issues/277)) ([81d38fe](https://github.com/GetStream/getstream-go/commit/81d38feaceee581da933ce568ec8edf272b80317))
* **security:** scope and expire SRT ingest tokens ([#274](https://github.com/GetStream/getstream-go/issues/274)) ([3f151f3](https://github.com/GetStream/getstream-go/commit/3f151f314fbbe16a556bd4d59ca7624bd04a7f83))
* **security:** scope workflow write permissions and guard Release PR body edits ([#271](https://github.com/GetStream/getstream-go/issues/271)) ([7591961](https://github.com/GetStream/getstream-go/commit/7591961f0601705d83bf391a28421eb5d0d1fe8e))

## [8.5.0](https://github.com/GetStream/getstream-go/compare/v8.4.0...v8.5.0) (2026-12-04)


### Features

* add analytics, experiment to ForYouConfig ([4358c8c](https://github.com/GetStream/getstream-go/commit/4358c8cadfe0bb8d382dde5e55974d220dc5cce9))
* add audio_config to AIVideoConfigRequest ([6fd94e7](https://github.com/GetStream/getstream-go/commit/6fd94e7646d8a0a76dd1ab381ba8de21fcbf1482))
* add audio_config to AIVideoConfigResponse ([6fd94e7](https://github.com/GetStream/getstream-go/commit/6fd94e7646d8a0a76dd1ab381ba8de21fcbf1482))
* add auto_translation to ChannelConfig ([acfefde](https://github.com/GetStream/getstream-go/commit/acfefde559fb8bae941ada2199dbbee0a6771687))
* add auto_translation to ChannelConfigOverrides ([acfefde](https://github.com/GetStream/getstream-go/commit/acfefde559fb8bae941ada2199dbbee0a6771687))
* add auto_translation to ChannelConfigWithInfo ([acfefde](https://github.com/GetStream/getstream-go/commit/acfefde559fb8bae941ada2199dbbee0a6771687))
* add auto_translation to ChannelTypeConfig ([acfefde](https://github.com/GetStream/getstream-go/commit/acfefde559fb8bae941ada2199dbbee0a6771687))
* add auto_translation to ConfigOverridesRequest ([acfefde](https://github.com/GetStream/getstream-go/commit/acfefde559fb8bae941ada2199dbbee0a6771687))
* add auto_translation to CreateChannelTypeRequest ([acfefde](https://github.com/GetStream/getstream-go/commit/acfefde559fb8bae941ada2199dbbee0a6771687))
* add auto_translation to CreateChannelTypeResponse ([acfefde](https://github.com/GetStream/getstream-go/commit/acfefde559fb8bae941ada2199dbbee0a6771687))
* add auto_translation to GetChannelTypeResponse ([acfefde](https://github.com/GetStream/getstream-go/commit/acfefde559fb8bae941ada2199dbbee0a6771687))
* add auto_translation to UpdateChannelTypeRequest ([acfefde](https://github.com/GetStream/getstream-go/commit/acfefde559fb8bae941ada2199dbbee0a6771687))
* add auto_translation to UpdateChannelTypeResponse ([acfefde](https://github.com/GetStream/getstream-go/commit/acfefde559fb8bae941ada2199dbbee0a6771687))
* add BindIngressStreamKey ([4715677](https://github.com/GetStream/getstream-go/commit/4715677d20c4f114828c2b6a80c97967e536cd02))
* add broadcasts_with_screenshare to BroadcastDailyRollup ([789585c](https://github.com/GetStream/getstream-go/commit/789585cdf6505a1fca681248cc0eaab953d7abd0))
* add budgets to GetRateLimitsResponse ([b765cc5](https://github.com/GetStream/getstream-go/commit/b765cc548b26c03ac7753ceed7df26ca95b9042d))
* add call_session_id, view to GetDailyDigest ([acfefde](https://github.com/GetStream/getstream-go/commit/acfefde559fb8bae941ada2199dbbee0a6771687))
* add capped, total to QueryAppealsResponse ([cea590b](https://github.com/GetStream/getstream-go/commit/cea590b77842b1fd2513bc9b4c8345d8edefe0ed))
* add channel_cids, messages_from, messages_to to ExportUsersRequest ([0e174cf](https://github.com/GetStream/getstream-go/commit/0e174cf65f98064df80fa1d5e5accd282247edac))
* add channel_type to BanRequest ([b1f908c](https://github.com/GetStream/getstream-go/commit/b1f908c790f13d7f208c054e022965c64bfe1e14))
* add channel_type to Unban ([b1f908c](https://github.com/GetStream/getstream-go/commit/b1f908c790f13d7f208c054e022965c64bfe1e14))
* add concurrency_max_by_5min to Audience ([acfefde](https://github.com/GetStream/getstream-go/commit/acfefde559fb8bae941ada2199dbbee0a6771687))
* add create_system_feeds to AddActivityRequest ([e3b7d23](https://github.com/GetStream/getstream-go/commit/e3b7d230cf7a1496c594f3ad2af1bc0a0f244b51))
* add create_system_feeds to UpsertActivitiesRequest ([e3b7d23](https://github.com/GetStream/getstream-go/commit/e3b7d230cf7a1496c594f3ad2af1bc0a0f244b51))
* add CreateIngressStreamKey ([4715677](https://github.com/GetStream/getstream-go/commit/4715677d20c4f114828c2b6a80c97967e536cd02))
* add deleted_by to ChatMessageResponse ([e3b7d23](https://github.com/GetStream/getstream-go/commit/e3b7d230cf7a1496c594f3ad2af1bc0a0f244b51))
* add deleted_by to MessageWithChannelResponse ([e3b7d23](https://github.com/GetStream/getstream-go/commit/e3b7d230cf7a1496c594f3ad2af1bc0a0f244b51))
* add DeleteIngressStreamKey ([4715677](https://github.com/GetStream/getstream-go/commit/4715677d20c4f114828c2b6a80c97967e536cd02))
* add direction, exclude_soft_deleted_channels, exclude_soft_deleted_messages to ExportUsersRequest ([240c7c2](https://github.com/GetStream/getstream-go/commit/240c7c24ced25c00854045f2def5803d05def91a))
* add disable_review_queue to ModerationDashboardPreferences ([6ba46f1](https://github.com/GetStream/getstream-go/commit/6ba46f191595d49604836252e42cf182f66015d0))
* add enable_hook_payload_compression to AppResponseFields ([65e87d7](https://github.com/GetStream/getstream-go/commit/65e87d7013b210bdfedec5c981a6dcb9de6a47bb))
* add feed_fid to BanRequest ([4c460b4](https://github.com/GetStream/getstream-go/commit/4c460b4176649a5bcd628a33f410c263045932bd))
* add feed_fid to Unban ([4c460b4](https://github.com/GetStream/getstream-go/commit/4c460b4176649a5bcd628a33f410c263045932bd))
* add filter_conditions to FeedsPolicyConfig ([4358c8c](https://github.com/GetStream/getstream-go/commit/4358c8cadfe0bb8d382dde5e55974d220dc5cce9))
* add filter_conditions to MarkChannelsReadRequest ([6fd94e7](https://github.com/GetStream/getstream-go/commit/6fd94e7646d8a0a76dd1ab381ba8de21fcbf1482))
* add filter_conditions to SetFeedsRetentionPolicyRequest ([4358c8c](https://github.com/GetStream/getstream-go/commit/4358c8cadfe0bb8d382dde5e55974d220dc5cce9))
* add GetIngressStreamKey ([4715677](https://github.com/GetStream/getstream-go/commit/4715677d20c4f114828c2b6a80c97967e536cd02))
* add include_count to QueryAppealsRequest ([cea590b](https://github.com/GetStream/getstream-go/commit/cea590b77842b1fd2513bc9b4c8345d8edefe0ed))
* add item_id to SubmitActionResponse ([2ce23db](https://github.com/GetStream/getstream-go/commit/2ce23dbad4bcdd6d695b4d4e5af41b2cf0668dac))
* add keyframe_config to AIVideoConfigRequest ([05ece0f](https://github.com/GetStream/getstream-go/commit/05ece0f1dc02e2a00912aea8db3c0a5870ffbe5b))
* add keyframe_config to AIVideoConfigResponse ([05ece0f](https://github.com/GetStream/getstream-go/commit/05ece0f1dc02e2a00912aea8db3c0a5870ffbe5b))
* add limit, next to GetBlockedUsers ([6fd94e7](https://github.com/GetStream/getstream-go/commit/6fd94e7646d8a0a76dd1ab381ba8de21fcbf1482))
* add message_delete_window, message_edit_window to ChannelConfig ([d77311c](https://github.com/GetStream/getstream-go/commit/d77311cd9e060fd7dfaa2e7ead685e535f2431c6))
* add message_delete_window, message_edit_window to ChannelConfigWithInfo ([d77311c](https://github.com/GetStream/getstream-go/commit/d77311cd9e060fd7dfaa2e7ead685e535f2431c6))
* add message_delete_window, message_edit_window to ChannelTypeConfig ([d77311c](https://github.com/GetStream/getstream-go/commit/d77311cd9e060fd7dfaa2e7ead685e535f2431c6))
* add message_delete_window, message_edit_window to CreateChannelTypeRequest ([d77311c](https://github.com/GetStream/getstream-go/commit/d77311cd9e060fd7dfaa2e7ead685e535f2431c6))
* add message_delete_window, message_edit_window to CreateChannelTypeResponse ([d77311c](https://github.com/GetStream/getstream-go/commit/d77311cd9e060fd7dfaa2e7ead685e535f2431c6))
* add message_delete_window, message_edit_window to GetChannelTypeResponse ([d77311c](https://github.com/GetStream/getstream-go/commit/d77311cd9e060fd7dfaa2e7ead685e535f2431c6))
* add message_delete_window, message_edit_window to UpdateChannelTypeRequest ([d77311c](https://github.com/GetStream/getstream-go/commit/d77311cd9e060fd7dfaa2e7ead685e535f2431c6))
* add message_delete_window, message_edit_window to UpdateChannelTypeResponse ([d77311c](https://github.com/GetStream/getstream-go/commit/d77311cd9e060fd7dfaa2e7ead685e535f2431c6))
* add message_schema to AppResponseFields ([4358c8c](https://github.com/GetStream/getstream-go/commit/4358c8cadfe0bb8d382dde5e55974d220dc5cce9))
* add message_schema to UpdateAppRequest ([4358c8c](https://github.com/GetStream/getstream-go/commit/4358c8cadfe0bb8d382dde5e55974d220dc5cce9))
* add next to GetBlockedUsersResponse ([6fd94e7](https://github.com/GetStream/getstream-go/commit/6fd94e7646d8a0a76dd1ab381ba8de21fcbf1482))
* add published_tracks to PublisherSession ([789585c](https://github.com/GetStream/getstream-go/commit/789585cdf6505a1fca681248cc0eaab953d7abd0))
* add QueryFeedBans ([4c460b4](https://github.com/GetStream/getstream-go/commit/4c460b4176649a5bcd628a33f410c263045932bd))
* add QueryFeedsEngagementStats ([4358c8c](https://github.com/GetStream/getstream-go/commit/4358c8cadfe0bb8d382dde5e55974d220dc5cce9))
* add redact_ids, redact_salt to ExportUsersRequest ([f539668](https://github.com/GetStream/getstream-go/commit/f539668ab5192e7d34f7039d5b726c348f629dbc))
* add request_id to ActivityFeedbackRequest ([4358c8c](https://github.com/GetStream/getstream-go/commit/4358c8cadfe0bb8d382dde5e55974d220dc5cce9))
* add screenshare_used to SourceHealth ([789585c](https://github.com/GetStream/getstream-go/commit/789585cdf6505a1fca681248cc0eaab953d7abd0))
* add status to AttachmentTranscriptResponse ([f40243e](https://github.com/GetStream/getstream-go/commit/f40243e5558275ac2accd3e317c7919607fe7915))
* add TranscribeMessage ([6ba46f1](https://github.com/GetStream/getstream-go/commit/6ba46f191595d49604836252e42cf182f66015d0))
* add UnbindIngressStreamKey ([4715677](https://github.com/GetStream/getstream-go/commit/4715677d20c4f114828c2b6a80c97967e536cd02))
* add webhook event IngressStreamKeyRejectedEvent ([4715677](https://github.com/GetStream/getstream-go/commit/4715677d20c4f114828c2b6a80c97967e536cd02))
* add webhook event MessageSchemaViolationEvent ([acfefde](https://github.com/GetStream/getstream-go/commit/acfefde559fb8bae941ada2199dbbee0a6771687))
* add webhook event ReactionSchemaViolationEvent ([acfefde](https://github.com/GetStream/getstream-go/commit/acfefde559fb8bae941ada2199dbbee0a6771687))


### Bug Fixes

* compare webhook signatures in constant time in Client.VerifyWebhook ([9bc5989](https://github.com/GetStream/getstream-go/commit/9bc5989340e63231f76144beca12e39c6ae28590))
* parse RFC 3339 timestamp strings in webhook payloads ([4c460b4](https://github.com/GetStream/getstream-go/commit/4c460b4176649a5bcd628a33f410c263045932bd))
* stop sending empty list query parameters such as sort= on GetReplies ([9bc5989](https://github.com/GetStream/getstream-go/commit/9bc5989340e63231f76144beca12e39c6ae28590))

## [8.4.0](https://github.com/GetStream/getstream-go/compare/v8.3.0...v8.4.0) (2026-11-23)


### Features

* add `VerifyAndParseSns` to verify the `signature` attribute on SNS HTTP(S) deliveries before parsing ([f9890fe](https://github.com/GetStream/getstream-go/commit/f9890fee8bc44e74544c54fdd32ec67c743ee74d))


### Bug Fixes

* `VerifyWebhookSignature` rejects an empty secret or signature, so `WebhookMiddleware` answers 401 when the secret is unset ([f9890fe](https://github.com/GetStream/getstream-go/commit/f9890fee8bc44e74544c54fdd32ec67c743ee74d))

## [8.3.0](https://github.com/GetStream/getstream-go/compare/v8.2.0...v8.3.0) (2026-11-23)


### Features

* add CreateDraft ([fe6ca40](https://github.com/GetStream/getstream-go/commit/fe6ca402801d4e0fe33dcc787c9c4e4382940856))
* add CreateMessageMark ([e3d831c](https://github.com/GetStream/getstream-go/commit/e3d831cf609264306b9fd110294cfedd5993b964))
* add DeleteScheduledActivity ([762c4e4](https://github.com/GetStream/getstream-go/commit/762c4e40bd56ac88ea9ed7a6f3fc5c1a30f332a1))
* add exclude_channel_cids to DeleteUsersRequest ([d8918e5](https://github.com/GetStream/getstream-go/commit/d8918e5622df1b3f08005adfa62186b5e8eb0695))
* add GetHookEvents ([fe6ca40](https://github.com/GetStream/getstream-go/commit/fe6ca402801d4e0fe33dcc787c9c4e4382940856))
* add GetScheduledActivity ([762c4e4](https://github.com/GetStream/getstream-go/commit/762c4e40bd56ac88ea9ed7a6f3fc5c1a30f332a1))
* add GetTrendingTopics ([11d25c0](https://github.com/GetStream/getstream-go/commit/11d25c06f4083ebe688d6094c90c8a0097b5dc3b))
* add ListPromotedTopics ([11d25c0](https://github.com/GetStream/getstream-go/commit/11d25c06f4083ebe688d6094c90c8a0097b5dc3b))
* add mark_groups, own_marks to ChatMessageResponse ([e3d831c](https://github.com/GetStream/getstream-go/commit/e3d831cf609264306b9fd110294cfedd5993b964))
* add mark_groups, own_marks to MessageResponse ([e3d831c](https://github.com/GetStream/getstream-go/commit/e3d831cf609264306b9fd110294cfedd5993b964))
* add mark_groups, own_marks to MessageWithChannelResponse ([e3d831c](https://github.com/GetStream/getstream-go/commit/e3d831cf609264306b9fd110294cfedd5993b964))
* add mark_groups, own_marks to SearchResultMessage ([e3d831c](https://github.com/GetStream/getstream-go/commit/e3d831cf609264306b9fd110294cfedd5993b964))
* add mark_types to ChannelConfig ([e3d831c](https://github.com/GetStream/getstream-go/commit/e3d831cf609264306b9fd110294cfedd5993b964))
* add mark_types to ChannelConfigWithInfo ([e3d831c](https://github.com/GetStream/getstream-go/commit/e3d831cf609264306b9fd110294cfedd5993b964))
* add mark_types to ChannelTypeConfig ([e3d831c](https://github.com/GetStream/getstream-go/commit/e3d831cf609264306b9fd110294cfedd5993b964))
* add mark_types to CreateChannelTypeRequest ([e3d831c](https://github.com/GetStream/getstream-go/commit/e3d831cf609264306b9fd110294cfedd5993b964))
* add mark_types to CreateChannelTypeResponse ([e3d831c](https://github.com/GetStream/getstream-go/commit/e3d831cf609264306b9fd110294cfedd5993b964))
* add mark_types to GetChannelTypeResponse ([e3d831c](https://github.com/GetStream/getstream-go/commit/e3d831cf609264306b9fd110294cfedd5993b964))
* add mark_types to UpdateChannelTypeRequest ([e3d831c](https://github.com/GetStream/getstream-go/commit/e3d831cf609264306b9fd110294cfedd5993b964))
* add mark_types to UpdateChannelTypeResponse ([e3d831c](https://github.com/GetStream/getstream-go/commit/e3d831cf609264306b9fd110294cfedd5993b964))
* add member_count, members to ScheduledMessageChannelResponse ([e3d831c](https://github.com/GetStream/getstream-go/commit/e3d831cf609264306b9fd110294cfedd5993b964))
* add message_marks to AppResponseFields ([e3d831c](https://github.com/GetStream/getstream-go/commit/e3d831cf609264306b9fd110294cfedd5993b964))
* add message_marks to UpdateAppRequest ([e3d831c](https://github.com/GetStream/getstream-go/commit/e3d831cf609264306b9fd110294cfedd5993b964))
* add ocr_rules, ocr_severity_rules to AIVideoConfig ([1f19249](https://github.com/GetStream/getstream-go/commit/1f19249e373e4ad1fb3da84071d8f988a177a21e))
* add ocr_rules, ocr_severity_rules to AIVideoConfigRequest ([1f19249](https://github.com/GetStream/getstream-go/commit/1f19249e373e4ad1fb3da84071d8f988a177a21e))
* add ocr_rules, ocr_severity_rules to AIVideoConfigResponse ([1f19249](https://github.com/GetStream/getstream-go/commit/1f19249e373e4ad1fb3da84071d8f988a177a21e))
* add PromoteTopics ([11d25c0](https://github.com/GetStream/getstream-go/commit/11d25c06f4083ebe688d6094c90c8a0097b5dc3b))
* add PublishScheduledActivityNow ([762c4e4](https://github.com/GetStream/getstream-go/commit/762c4e40bd56ac88ea9ed7a6f3fc5c1a30f332a1))
* add QueryFeedsReactions ([762c4e4](https://github.com/GetStream/getstream-go/commit/762c4e40bd56ac88ea9ed7a6f3fc5c1a30f332a1))
* add QueryMessageMarks ([e3d831c](https://github.com/GetStream/getstream-go/commit/e3d831cf609264306b9fd110294cfedd5993b964))
* add QueryScheduledActivities ([762c4e4](https://github.com/GetStream/getstream-go/commit/762c4e40bd56ac88ea9ed7a6f3fc5c1a30f332a1))
* add quoted_message to ScheduledMessageContentResponse ([2c44213](https://github.com/GetStream/getstream-go/commit/2c44213523f6168655dbbc072dddf349d22d2b16))
* add ScheduleActivity ([762c4e4](https://github.com/GetStream/getstream-go/commit/762c4e40bd56ac88ea9ed7a6f3fc5c1a30f332a1))
* add skip_feed_creation to GetOrCreateFeedRequest ([762c4e4](https://github.com/GetStream/getstream-go/commit/762c4e40bd56ac88ea9ed7a6f3fc5c1a30f332a1))
* add soft_unread to NotificationMarkUnreadEvent ([fe6ca40](https://github.com/GetStream/getstream-go/commit/fe6ca402801d4e0fe33dcc787c9c4e4382940856))
* add soft_unread to ReadStateResponse ([fe6ca40](https://github.com/GetStream/getstream-go/commit/fe6ca402801d4e0fe33dcc787c9c4e4382940856))
* add soft_unread to UnreadCountsChannel ([fe6ca40](https://github.com/GetStream/getstream-go/commit/fe6ca402801d4e0fe33dcc787c9c4e4382940856))
* add trending to ForYouConfig ([11d25c0](https://github.com/GetStream/getstream-go/commit/11d25c06f4083ebe688d6094c90c8a0097b5dc3b))
* add UnpromoteTopics ([11d25c0](https://github.com/GetStream/getstream-go/commit/11d25c06f4083ebe688d6094c90c8a0097b5dc3b))
* add UpdateScheduledActivity ([762c4e4](https://github.com/GetStream/getstream-go/commit/762c4e40bd56ac88ea9ed7a6f3fc5c1a30f332a1))
* add validate to CreateBlockListRequest ([fe6ca40](https://github.com/GetStream/getstream-go/commit/fe6ca402801d4e0fe33dcc787c9c4e4382940856))
* add validate to UpdateBlockListRequest ([fe6ca40](https://github.com/GetStream/getstream-go/commit/fe6ca402801d4e0fe33dcc787c9c4e4382940856))
* add voice_transcript to Attachment ([bc95105](https://github.com/GetStream/getstream-go/commit/bc95105c894f5d1ee7b89fb6419efa6634786069))
* add voice_transcript to GetOGResponse ([bc95105](https://github.com/GetStream/getstream-go/commit/bc95105c894f5d1ee7b89fb6419efa6634786069))
* add voice_transcription to ChannelConfig ([bc95105](https://github.com/GetStream/getstream-go/commit/bc95105c894f5d1ee7b89fb6419efa6634786069))
* add voice_transcription to ChannelConfigOverrides ([bc95105](https://github.com/GetStream/getstream-go/commit/bc95105c894f5d1ee7b89fb6419efa6634786069))
* add voice_transcription to ChannelConfigWithInfo ([bc95105](https://github.com/GetStream/getstream-go/commit/bc95105c894f5d1ee7b89fb6419efa6634786069))
* add voice_transcription to ChannelTypeConfig ([bc95105](https://github.com/GetStream/getstream-go/commit/bc95105c894f5d1ee7b89fb6419efa6634786069))
* add voice_transcription to ConfigOverridesRequest ([bc95105](https://github.com/GetStream/getstream-go/commit/bc95105c894f5d1ee7b89fb6419efa6634786069))
* add voice_transcription to CreateChannelTypeRequest ([bc95105](https://github.com/GetStream/getstream-go/commit/bc95105c894f5d1ee7b89fb6419efa6634786069))
* add voice_transcription to CreateChannelTypeResponse ([bc95105](https://github.com/GetStream/getstream-go/commit/bc95105c894f5d1ee7b89fb6419efa6634786069))
* add voice_transcription to GetChannelTypeResponse ([bc95105](https://github.com/GetStream/getstream-go/commit/bc95105c894f5d1ee7b89fb6419efa6634786069))
* add voice_transcription to UpdateChannelTypeRequest ([bc95105](https://github.com/GetStream/getstream-go/commit/bc95105c894f5d1ee7b89fb6419efa6634786069))
* add voice_transcription to UpdateChannelTypeResponse ([bc95105](https://github.com/GetStream/getstream-go/commit/bc95105c894f5d1ee7b89fb6419efa6634786069))
* add webhook event ScheduledActivityFailedEvent ([762c4e4](https://github.com/GetStream/getstream-go/commit/762c4e40bd56ac88ea9ed7a6f3fc5c1a30f332a1))
* add webhook event ScheduledActivityPublishedEvent ([762c4e4](https://github.com/GetStream/getstream-go/commit/762c4e40bd56ac88ea9ed7a6f3fc5c1a30f332a1))

## [8.2.0](https://github.com/GetStream/getstream-go/compare/v8.1.0...v8.2.0) (2026-11-13)


### Features

* add agent_recommendation to ActionLogResponse ([4c351db](https://github.com/GetStream/getstream-go/commit/4c351db73e55a9e8456b0aba7f7c1dbbe352ed6d))
* add agent_recommendation to SubmitActionRequest ([4c351db](https://github.com/GetStream/getstream-go/commit/4c351db73e55a9e8456b0aba7f7c1dbbe352ed6d))
* add agent_review to GetReviewQueueItemResponse ([4c351db](https://github.com/GetStream/getstream-go/commit/4c351db73e55a9e8456b0aba7f7c1dbbe352ed6d))
* add agent_review to ReviewQueueItemResponse ([4c351db](https://github.com/GetStream/getstream-go/commit/4c351db73e55a9e8456b0aba7f7c1dbbe352ed6d))
* add agent_review to UpdateAppRequest ([4c351db](https://github.com/GetStream/getstream-go/commit/4c351db73e55a9e8456b0aba7f7c1dbbe352ed6d))
* add agent_review, effective_agent_review to AppResponseFields ([4c351db](https://github.com/GetStream/getstream-go/commit/4c351db73e55a9e8456b0aba7f7c1dbbe352ed6d))
* add CountReviewQueue ([2af9128](https://github.com/GetStream/getstream-go/commit/2af91285c02a45e7038b15b0fc729b191740d715))
* add custom_format to ImportV2TaskSettings ([792c198](https://github.com/GetStream/getstream-go/commit/792c19888c14f98361ca9f8094f39bc9988c1137))
* add diversify to ArrangeConfig ([96284f8](https://github.com/GetStream/getstream-go/commit/96284f86e926294eba923086872acedbbe02b29f))
* add expected_value to CallCustomPropertyParameters ([96284f8](https://github.com/GetStream/getstream-go/commit/96284f86e926294eba923086872acedbbe02b29f))
* add expected_value to ContentCustomPropertyCountParameters ([96284f8](https://github.com/GetStream/getstream-go/commit/96284f86e926294eba923086872acedbbe02b29f))
* add expected_value to ContentCustomPropertyParameters ([96284f8](https://github.com/GetStream/getstream-go/commit/96284f86e926294eba923086872acedbbe02b29f))
* add expected_value to UserCustomPropertyParameters ([96284f8](https://github.com/GetStream/getstream-go/commit/96284f86e926294eba923086872acedbbe02b29f))
* add GetAgentReviewStatus ([4c351db](https://github.com/GetStream/getstream-go/commit/4c351db73e55a9e8456b0aba7f7c1dbbe352ed6d))
* add include_soft_deleted_channel to GetChannel ([96284f8](https://github.com/GetStream/getstream-go/commit/96284f86e926294eba923086872acedbbe02b29f))
* add item_count_capped, item_count_pending to ModerationQueueResponse ([2af9128](https://github.com/GetStream/getstream-go/commit/2af91285c02a45e7038b15b0fc729b191740d715))
* add limit, offset to ListImports ([792c198](https://github.com/GetStream/getstream-go/commit/792c19888c14f98361ca9f8094f39bc9988c1137))
* add ListAgentFeedback ([4c351db](https://github.com/GetStream/getstream-go/commit/4c351db73e55a9e8456b0aba7f7c1dbbe352ed6d))
* add matched_blocklists to ModerationRulesTriggeredEvent ([5b94ba3](https://github.com/GetStream/getstream-go/commit/5b94ba36bb7ea8376179ee3e18e3488fd3985009))
* add moderation_payload to ModerationCheckCompletedEvent ([98942f1](https://github.com/GetStream/getstream-go/commit/98942f11bd211bcc60f813dbfc65a2e59171b9f4))
* add reasoning_effort to ModerationEngineConfigRequest ([ecd158f](https://github.com/GetStream/getstream-go/commit/ecd158f0711c6a75fa456efa5517ea8d2a3523f7))
* add reasoning_effort to ModerationEngineConfigResponse ([ecd158f](https://github.com/GetStream/getstream-go/commit/ecd158f0711c6a75fa456efa5517ea8d2a3523f7))
* add remove_future_channels_ban to Unban ([aab8357](https://github.com/GetStream/getstream-go/commit/aab8357eb7d309555590e10e69f868e70f5c409e))
* add SearchAll ([98942f1](https://github.com/GetStream/getstream-go/commit/98942f11bd211bcc60f813dbfc65a2e59171b9f4))
* add severities to ClosedCaptionRuleParameters ([2723e90](https://github.com/GetStream/getstream-go/commit/2723e90b45dfa329fb1c904fc34d9b88b9746a5f))
* add severities to IPFlagCountRuleParameters ([96284f8](https://github.com/GetStream/getstream-go/commit/96284f86e926294eba923086872acedbbe02b29f))
* add severities to OCRContentParameters ([96284f8](https://github.com/GetStream/getstream-go/commit/96284f86e926294eba923086872acedbbe02b29f))
* add severities to TextContentParameters ([96284f8](https://github.com/GetStream/getstream-go/commit/96284f86e926294eba923086872acedbbe02b29f))
* add severities to TextRuleParameters ([96284f8](https://github.com/GetStream/getstream-go/commit/96284f86e926294eba923086872acedbbe02b29f))
* add skip_viewer_visibility to GetActivity ([11b8924](https://github.com/GetStream/getstream-go/commit/11b8924586965f8ce2f04d18035403431bd6f998))
* add strictness to ModerationEngineConfigRequest ([99edac4](https://github.com/GetStream/getstream-go/commit/99edac4d3d6576c24faf787dc0a1c688142badeb))
* add strictness to ModerationEngineConfigResponse ([99edac4](https://github.com/GetStream/getstream-go/commit/99edac4d3d6576c24faf787dc0a1c688142badeb))
* add SubmitAgentFeedback ([4c351db](https://github.com/GetStream/getstream-go/commit/4c351db73e55a9e8456b0aba7f7c1dbbe352ed6d))


### Bug Fixes

* limit decompressed webhook payloads to 10 MiB, configurable with MaxWebhookPayloadBytes ([96284f8](https://github.com/GetStream/getstream-go/commit/96284f86e926294eba923086872acedbbe02b29f))

## [8.1.0](https://github.com/GetStream/getstream-go/compare/v8.0.0...v8.1.0) (2026-11-06)


### Features

* add activity_ids, include_deleted to ExportFeedsByTypeRequest ([ff9b869](https://github.com/GetStream/getstream-go/commit/ff9b86922e38c5e38aa83e41b12f0f02727a94f6))
* add ban_from_future_channels to UserBannedEvent ([40b6eaa](https://github.com/GetStream/getstream-go/commit/40b6eaa9df4f10988c611df193d9b24531b79ffd))
* add CancelExportFeeds ([ff9b869](https://github.com/GetStream/getstream-go/commit/ff9b86922e38c5e38aa83e41b12f0f02727a94f6))
* add channel_cid, matched_labels, severity to ModerationRulesTriggeredEvent ([ff9b869](https://github.com/GetStream/getstream-go/commit/ff9b86922e38c5e38aa83e41b12f0f02727a94f6))
* add channel_type to DeleteRetentionPolicyRequest ([12c041b](https://github.com/GetStream/getstream-go/commit/12c041b46dff1a1509367ec09f634342e37daa48))
* add channel_type to RetentionRunResponse ([12c041b](https://github.com/GetStream/getstream-go/commit/12c041b46dff1a1509367ec09f634342e37daa48))
* add channel_type to SetRetentionPolicyRequest ([12c041b](https://github.com/GetStream/getstream-go/commit/12c041b46dff1a1509367ec09f634342e37daa48))
* add channel_type_rule to SetRetentionPolicyResponse ([12c041b](https://github.com/GetStream/getstream-go/commit/12c041b46dff1a1509367ec09f634342e37daa48))
* add channel_type_rules to GetRetentionPolicyResponse ([12c041b](https://github.com/GetStream/getstream-go/commit/12c041b46dff1a1509367ec09f634342e37daa48))
* add country_codes to AnalyzeRequest ([ff9b869](https://github.com/GetStream/getstream-go/commit/ff9b86922e38c5e38aa83e41b12f0f02727a94f6))
* add country_codes to CheckRequest ([ff9b869](https://github.com/GetStream/getstream-go/commit/ff9b86922e38c5e38aa83e41b12f0f02727a94f6))
* add country_codes to ModerationPayload ([ff9b869](https://github.com/GetStream/getstream-go/commit/ff9b86922e38c5e38aa83e41b12f0f02727a94f6))
* add country_codes to ReviewQueueItemResponse ([ff9b869](https://github.com/GetStream/getstream-go/commit/ff9b86922e38c5e38aa83e41b12f0f02727a94f6))
* add DeleteHistoryWindowTeams ([ff9b869](https://github.com/GetStream/getstream-go/commit/ff9b86922e38c5e38aa83e41b12f0f02727a94f6))
* add dwell_ms, position, request_id to TrackActivityMetricsEvent ([12c041b](https://github.com/GetStream/getstream-go/commit/12c041b46dff1a1509367ec09f634342e37daa48))
* add dwell, exploration to ForYouConfig ([12c041b](https://github.com/GetStream/getstream-go/commit/12c041b46dff1a1509367ec09f634342e37daa48))
* add engine to ConfigResponse ([ff9b869](https://github.com/GetStream/getstream-go/commit/ff9b86922e38c5e38aa83e41b12f0f02727a94f6))
* add engine to UpsertConfigRequest ([ff9b869](https://github.com/GetStream/getstream-go/commit/ff9b86922e38c5e38aa83e41b12f0f02727a94f6))
* add explicit_urls_only to BlockListConfig ([ff9b869](https://github.com/GetStream/getstream-go/commit/ff9b86922e38c5e38aa83e41b12f0f02727a94f6))
* add extra_opts to CallSettingsResponse ([479f6db](https://github.com/GetStream/getstream-go/commit/479f6dbd1fccdf3698d111af798ebbcbd2d4fb4f))
* add failed_reason, oldest_source_message_id, truncated to ChannelForkResponse ([ff9b869](https://github.com/GetStream/getstream-go/commit/ff9b86922e38c5e38aa83e41b12f0f02727a94f6))
* add failed_reason, oldest_source_message_id, truncated to ChannelForkSummary ([ff9b869](https://github.com/GetStream/getstream-go/commit/ff9b86922e38c5e38aa83e41b12f0f02727a94f6))
* add fork to ChannelResponse ([ff9b869](https://github.com/GetStream/getstream-go/commit/ff9b86922e38c5e38aa83e41b12f0f02727a94f6))
* add friend_type, max_friends, min_friends, reaction_types to ActivitySelectorConfig ([d0c9187](https://github.com/GetStream/getstream-go/commit/d0c9187a6933b7bd02d564cacc0a1ced796d662f))
* add friend_type, max_friends, min_friends, reaction_types to ActivitySelectorConfigResponse ([d0c9187](https://github.com/GetStream/getstream-go/commit/d0c9187a6933b7bd02d564cacc0a1ced796d662f))
* add GetConfigVersion ([d0c9187](https://github.com/GetStream/getstream-go/commit/d0c9187a6933b7bd02d564cacc0a1ced796d662f))
* add GetHistoryWindowTeams ([ff9b869](https://github.com/GetStream/getstream-go/commit/ff9b86922e38c5e38aa83e41b12f0f02727a94f6))
* add GetNotificationStatus ([12c041b](https://github.com/GetStream/getstream-go/commit/12c041b46dff1a1509367ec09f634342e37daa48))
* add include_reasons to EnrichmentOptions ([ff9b869](https://github.com/GetStream/getstream-go/commit/ff9b86922e38c5e38aa83e41b12f0f02727a94f6))
* add language, translated to CallTranscription ([ff9b869](https://github.com/GetStream/getstream-go/commit/ff9b86922e38c5e38aa83e41b12f0f02727a94f6))
* add limit, offset to ListPolicyTestSets ([12c041b](https://github.com/GetStream/getstream-go/commit/12c041b46dff1a1509367ec09f634342e37daa48))
* add ListConfigVersions ([d0c9187](https://github.com/GetStream/getstream-go/commit/d0c9187a6933b7bd02d564cacc0a1ced796d662f))
* add name to V2DeleteTemplate ([12c041b](https://github.com/GetStream/getstream-go/commit/12c041b46dff1a1509367ec09f634342e37daa48))
* add ocr_severity_rules to AIImageConfig ([ff9b869](https://github.com/GetStream/getstream-go/commit/ff9b86922e38c5e38aa83e41b12f0f02727a94f6))
* add position to ActivityResponse ([12c041b](https://github.com/GetStream/getstream-go/commit/12c041b46dff1a1509367ec09f634342e37daa48))
* add PublishConfigVersion ([d0c9187](https://github.com/GetStream/getstream-go/commit/d0c9187a6933b7bd02d564cacc0a1ced796d662f))
* add published_version to ConfigResponse ([d0c9187](https://github.com/GetStream/getstream-go/commit/d0c9187a6933b7bd02d564cacc0a1ced796d662f))
* add published_version to ModerationConfig ([d0c9187](https://github.com/GetStream/getstream-go/commit/d0c9187a6933b7bd02d564cacc0a1ced796d662f))
* add QueryDeletedChannels ([ff9b869](https://github.com/GetStream/getstream-go/commit/ff9b86922e38c5e38aa83e41b12f0f02727a94f6))
* add reason to MarkReviewedRequestPayload ([ff9b869](https://github.com/GetStream/getstream-go/commit/ff9b86922e38c5e38aa83e41b12f0f02727a94f6))
* add reason to RestoreActionRequestPayload ([ff9b869](https://github.com/GetStream/getstream-go/commit/ff9b86922e38c5e38aa83e41b12f0f02727a94f6))
* add reasons to ActivityResponse ([ff9b869](https://github.com/GetStream/getstream-go/commit/ff9b86922e38c5e38aa83e41b12f0f02727a94f6))
* add request_id to GetOrCreateFeedResponse ([12c041b](https://github.com/GetStream/getstream-go/commit/12c041b46dff1a1509367ec09f634342e37daa48))
* add restore_shadowed_messages to UnbanActionRequestPayload ([12c041b](https://github.com/GetStream/getstream-go/commit/12c041b46dff1a1509367ec09f634342e37daa48))
* add SaveConfigVersion ([d0c9187](https://github.com/GetStream/getstream-go/commit/d0c9187a6933b7bd02d564cacc0a1ced796d662f))
* add SetHistoryWindowTeams ([ff9b869](https://github.com/GetStream/getstream-go/commit/ff9b86922e38c5e38aa83e41b12f0f02727a94f6))
* add viewer_location_radius_km to ActivitySelectorConfig ([ff9b869](https://github.com/GetStream/getstream-go/commit/ff9b86922e38c5e38aa83e41b12f0f02727a94f6))
* add viewer_location_radius_km to ActivitySelectorConfigResponse ([ff9b869](https://github.com/GetStream/getstream-go/commit/ff9b86922e38c5e38aa83e41b12f0f02727a94f6))
* add webhook event AsyncExportFeedsSuccessEvent ([ff9b869](https://github.com/GetStream/getstream-go/commit/ff9b86922e38c5e38aa83e41b12f0f02727a94f6))


### Bug Fixes

* ExportFeedsApp sends include_deleted and types in the request body ([ff9b869](https://github.com/GetStream/getstream-go/commit/ff9b86922e38c5e38aa83e41b12f0f02727a94f6))

## [8.0.0](https://github.com/GetStream/getstream-go/compare/v7.1.1...v8.0.0) (2026-10-28)


### ⚠ BREAKING CHANGES

* [FLU-1105] regenerate the client from openapi-v239.93.2 ([#179](https://github.com/GetStream/getstream-go/issues/179))

### Features

* [FLU-1105] regenerate the client from openapi-v239.93.2 ([#179](https://github.com/GetStream/getstream-go/issues/179)) ([c9f8d3a](https://github.com/GetStream/getstream-go/commit/c9f8d3af0fcd18ac9c74a3de83cd5ea0231818b4))

## [7.1.1](https://github.com/GetStream/getstream-go/compare/v7.1.0...v7.1.1) (2026-10-01)


### Performance Improvements

* raise the default connection pool size from 5 to 100 ([#173](https://github.com/GetStream/getstream-go/issues/173)) ([93d769a](https://github.com/GetStream/getstream-go/commit/93d769abcbc9f35784887356c92bdc6ebc5cacaf))

## [7.1.0](https://github.com/GetStream/getstream-go/compare/v7.0.0...v7.1.0) (2026-09-10)


### Features

* [FEEDS-1763.1] regenerate OpenAPI client ([#159](https://github.com/GetStream/getstream-go/issues/159)) ([2557858](https://github.com/GetStream/getstream-go/commit/25578587ab95b1b3832fecdfce1e9b7cebd2ba1b))

## [7.0.0](https://github.com/GetStream/getstream-go/compare/v6.0.0...v7.0.0) (2026-09-02)


### ⚠ BREAKING CHANGES

* `CreateReminder` returns `*StreamResponse[CreateReminderResponse]`; reminder fields moved to `.Data.Reminder` ([#153](https://github.com/GetStream/getstream-go/issues/153))
* `TranslateMessage` returns `*StreamResponse[TranslateMessageResponse]` instead of `MessageActionResponse` ([#153](https://github.com/GetStream/getstream-go/issues/153))
* `UpsertConfigRequest.AiVideoConfig` is `*AIVideoConfigRequest` instead of `*AIVideoConfig` ([#153](https://github.com/GetStream/getstream-go/issues/153))
* `GetDailyDigestRequest.AppID` is renamed to `TargetAppID` ([#153](https://github.com/GetStream/getstream-go/issues/153))
* import path changes from `github.com/GetStream/getstream-go/v6` to `github.com/GetStream/getstream-go/v7` ([#155](https://github.com/GetStream/getstream-go/issues/155))

### Features

* [FEEDS-1830] regenerate OpenAPI client ([#153](https://github.com/GetStream/getstream-go/issues/153)) ([cb5db43](https://github.com/GetStream/getstream-go/commit/cb5db43d72f0501cddd22abd79a49753299e2a4d))

## [6.0.0](https://github.com/GetStream/getstream-go/compare/v5.4.0...v6.0.0) (2026-08-27)


### ⚠ BREAKING CHANGES

* pointerize optional arrays and maps on request types ([#151](https://github.com/GetStream/getstream-go/issues/151))
* regenerate from protocol v237.1.3 and move the module to /v6 ([#147](https://github.com/GetStream/getstream-go/issues/147))

### Features

* pointerize optional arrays and maps on request types ([#151](https://github.com/GetStream/getstream-go/issues/151)) ([5f2b12f](https://github.com/GetStream/getstream-go/commit/5f2b12fa1a8a9f7e93c3d673c524c85577644a9e))
* regenerate from protocol v237.1.3 and move the module to /v6 ([#147](https://github.com/GetStream/getstream-go/issues/147)) ([dcaa874](https://github.com/GetStream/getstream-go/commit/dcaa8747aa2bcbf11b79977d1b6ad259648035d6))

## [5.4.0](https://github.com/GetStream/getstream-go/compare/v5.3.0...v5.4.0) (2026-08-27)


### Features

* regenerate from protocol v236.2.0 (pinned messages, predefined filters, permission writes, feed counts) ([#144](https://github.com/GetStream/getstream-go/issues/144)) ([eceb74b](https://github.com/GetStream/getstream-go/commit/eceb74b819e345f75bfdd686f180da042f595d79))

## [5.3.0](https://github.com/GetStream/getstream-go/compare/v5.2.0...v5.3.0) (2026-08-17)


### Features

* regenerate from chat master (other_media on ModerationPayload) ([#141](https://github.com/GetStream/getstream-go/issues/141)) ([f81c07f](https://github.com/GetStream/getstream-go/commit/f81c07facc8df5ddbf6cbbdd1ef576b3d7b23893))

## [5.2.0](https://github.com/GetStream/getstream-go/compare/v5.1.1...v5.2.0) (2026-08-12)


### Bug Fixes

* name the HTTP status when the error body is not JSON ([#137](https://github.com/GetStream/getstream-go/issues/137)) ([7f6ed96](https://github.com/GetStream/getstream-go/commit/7f6ed96b14499c3a9da86e5da3768bc20cdb9977))

### [5.1.1](https://github.com/GetStream/getstream-go/compare/v5.1.0...v5.1.1) (2026-07-27)


### Bug Fixes

* v5 follow-ups: Version() prefix, migration guide, release major guard ([#134](https://github.com/GetStream/getstream-go/issues/134)) ([2f22261](https://github.com/GetStream/getstream-go/commit/2f2226123244c9fa3d27b595f798b8e3886d95d2))

## [5.1.0](https://github.com/GetStream/getstream-go/compare/v4.2.2...v5.1.0) (2026-07-24)


### Features

* add opt-in retry for rate-limited and transport-failed requests ([#129](https://github.com/GetStream/getstream-go/issues/129)) ([a851a68](https://github.com/GetStream/getstream-go/commit/a851a68d2bf9418030ea8f11f737324696b6c24f))
* emit structured log events and redact secrets from debug logs ([#128](https://github.com/GetStream/getstream-go/issues/128)) ([85bffd0](https://github.com/GetStream/getstream-go/commit/85bffd04db4ac8984cb541da0cc9b56b9dac30f7))


### Bug Fixes

* align go module path with the v5 major version ([#130](https://github.com/GetStream/getstream-go/issues/130)) ([e4b36ff](https://github.com/GetStream/getstream-go/commit/e4b36ffa6a05e81f83277c90f59d3cb8f20383e2))

## 5.0.0 (2026-07-15)

> Withdrawn. These changes shipped in 5.1.0. See [MIGRATION_v4_to_v5.md](MIGRATION_v4_to_v5.md).


### ⚠ BREAKING CHANGES

* add GetChannel endpoint (#123)

### Features

* add GetChannel endpoint ([#123](https://github.com/GetStream/getstream-go/issues/123)) ([070f2e1](https://github.com/GetStream/getstream-go/commit/070f2e143ca7410bd5a5e3f1a96c3d711ec3ff57))

### [4.2.2](https://github.com/GetStream/getstream-go/compare/v4.2.1...v4.2.2) (2026-06-30)


### Features

* Update OpenAPI specs ([#120](https://github.com/GetStream/getstream-go/issues/120)) ([eb3092b](https://github.com/GetStream/getstream-go/commit/eb3092b6990dc33bb45e1107cdde8febc1559c55))

### [4.2.1](https://github.com/GetStream/getstream-go/compare/v4.2.0...v4.2.1) (2026-06-30)

## [4.2.0](https://github.com/GetStream/getstream-go/compare/v4.1.2...v4.2.0) (2026-06-16)


### Features

* add segment management methods to ChatClient ([#114](https://github.com/GetStream/getstream-go/issues/114)) ([566815e](https://github.com/GetStream/getstream-go/commit/566815e6f5c5aa9fcd447d10f140df9d6e6e6677))

### [4.1.2](https://github.com/GetStream/getstream-go/compare/v4.1.1...v4.1.2) (2026-06-15)


### Features

* [CHA-2958] standardize error handling ([#112](https://github.com/GetStream/getstream-go/issues/112)) ([fcd20e7](https://github.com/GetStream/getstream-go/commit/fcd20e7beeb240527adac2face785fe944237720))

## [4.2.0](https://github.com/GetStream/getstream-go/compare/v4.1.1...v4.2.0) (2026-MM-DD)

### Features

* Added segment management methods to `ChatClient`: `CreateSegment`, `UpdateSegment`, and `AddSegmentTargets`. Segments targeted by a campaign can now be created and edited through the SDK, completing the campaign workflow without falling back to raw REST ([CHA-3483](https://linear.app/stream/issue/CHA-3483)).
* Standardized error handling per the Server-Side SDK Error Handling Spec ([CHA-2958](https://linear.app/stream/issue/CHA-2958)).
  * Four sentinel error categories on the existing `*StreamError`: `ErrApiResponse`, `ErrRateLimited`, `ErrTransport`, `ErrTaskFailed`. Use `errors.Is(err, ...)` to branch and `errors.As(err, &streamErr)` to extract typed fields. `ErrRateLimited` also satisfies `errors.Is(err, ErrApiResponse)`.
  * New fields on `StreamError`: `Unrecoverable`, `Details`, `RawResponseBody`, `RetryAfter`, `ErrorType`, `Task`. No existing field accesses change.
  * Transport-layer failures (connection reset / refused, timeout, DNS, TLS, broken pipe) are now wrapped at the HTTP-client boundary into `*StreamError` with `ErrTransport`; the original error is preserved via `errors.Unwrap`. `ErrorType` is one of `connection_reset`, `timeout`, `dns_failure`, `tls_handshake_failed`, `unknown` (matches the logging spec error.type enum).
  * `Retry-After` response header is parsed on HTTP 429 (both RFC 7231 §7.1.3 integer-seconds and HTTP-date forms) and exposed as `StreamError.RetryAfter`. Auto-retry is **not** part of this SDK; callers compose their own retry strategy using `RetryAfter` and `Unrecoverable`.
  * Unparseable error bodies (HTTP response received but JSON envelope malformed or absent) surface as `ErrApiResponse` with `code=0`, `Message="failed to parse error response"`, and the raw body preserved on `RawResponseBody`. The JSON parse error is reachable via the cause chain.
  * New public helper `WaitForTask(ctx, client, taskID, opts...)` polls the task-status endpoint until terminal state. On `status="failed"` returns `*StreamError` with `ErrTaskFailed` and `Task` populated from the backend's `ErrorResult`. On timeout / context cancellation returns `*StreamError` with `ErrTransport` and `ErrorType="timeout"`. Defaults: 1s poll interval, 60s wait timeout — override with `WithWaitForTaskPollInterval` / `WithWaitForTaskTimeout`.
  * Internal `stack.Wrap` helper (~30 lines, `runtime.Caller`-based, no external dependency) replaces `fmt.Errorf("...: %w", err)` in every user-facing path. `fmt.Sprintf("%+v", err)` now prints the captured wrap site for any error produced by the SDK.

* Explicit HTTP connection pool configuration ([CHA-2956](https://linear.app/stream/issue/CHA-2956/connection-pooling)).
  Four new functional options:
    * `WithMaxConnsPerHost(int)`: default `5`
    * `WithIdleTimeout(time.Duration)`: default `55s`
    * `WithConnectTimeout(time.Duration)`: default `10s`
    * `WithRequestTimeout(time.Duration)`: default `30s` (was `6s`; see Behavior changes)
  These tune the underlying `*http.Transport`. `WithHTTPClient` continues to act as an escape hatch; when set, none of the four new options apply.
* INFO log on client construction lists the effective pool config.

### Behavior changes

* **Default `RequestTimeout` is now `30s` (was `6s`).** Aligns the Go SDK with the cross-SDK contract in CHA-2956. Existing callers using `WithTimeout(...)` are unaffected. Callers relying on the 6s ceiling for fail-fast behavior should pass `WithRequestTimeout(6 * time.Second)` (or `WithTimeout(...)`, kept as an alias for backward compatibility).
* Default HTTP transport now caps connections per host at `5` and closes idle sockets after `55s` (vs. unlimited / unbounded previously). Behavior matches legacy `stream-chat-go` (5 / 59s) modulo the 4s tighter idle window.

### [4.1.1](https://github.com/GetStream/getstream-go/compare/v4.1.0...v4.1.1) (2026-05-21)

## [4.1.0](https://github.com/GetStream/getstream-go/compare/v4.0.6...v4.1.0) (2026-05-01)

### [4.0.6](https://github.com/GetStream/getstream-go/compare/v4.0.4...v4.0.6) (2026-04-23)


### Features

* add bookmark for comments ([#97](https://github.com/GetStream/getstream-go/issues/97)) ([7e41662](https://github.com/GetStream/getstream-go/commit/7e41662f20af4df9bf30040da2448c44d594b8e8))
* regenerate from latest OpenAPI spec, keep only retention runs test ([5d543c4](https://github.com/GetStream/getstream-go/commit/5d543c48dc4b14fb3d95f538031f0e3029c2618c))
* update opnepai specs ([3f28e35](https://github.com/GetStream/getstream-go/commit/3f28e35d9eb9c193222724e748f92e41d29e2f4c))


### Bug Fixes

* skip retention tests when endpoints unavailable (404) ([faff5e6](https://github.com/GetStream/getstream-go/commit/faff5e66c79c1f30a7adddefa8d59c7ad1c25bbb))

### [4.0.4](https://github.com/GetStream/getstream-go/compare/v4.0.3...v4.0.4) (2026-03-31)

### [4.0.3](https://github.com/GetStream/getstream-go/compare/v4.0.2...v4.0.3) (2026-03-23)

### [4.0.2](https://github.com/GetStream/getstream-go/compare/v4.0.1...v4.0.2) (2026-03-19)


### Bug Fixes

* add omitempty on pointer types ([#87](https://github.com/GetStream/getstream-go/issues/87)) ([e98f4c9](https://github.com/GetStream/getstream-go/commit/e98f4c9b020dc854b53a728297a8674713da0d16))

### [4.0.1](https://github.com/GetStream/getstream-go/compare/v4.0.0...v4.0.1) (2026-03-19)

## [4.0.0](https://github.com/GetStream/getstream-go/compare/v3.9.0...v4.0.0) (2026-03-05)

### Breaking Changes

- Type names across all products now follow the OpenAPI spec naming convention: response types are suffixed with `Response`, input types with `Request`. See [MIGRATION_v3_to_v4.md](./MIGRATION_v3_to_v4.md) for the complete rename mapping.
- `Event` (WebSocket envelope type) renamed to `WSEvent`. Base event type renamed from `BaseEvent` to `Event` (with field `type` instead of `T`).
- Event composition changed from monolithic `*Preset` embeds to modular `Has*` types (`HasChannel`, `HasMessage`, `HasUserCommonFields`, etc.).
- `Pager` renamed to `PagerResponse` and migrated from offset-based to cursor-based pagination (`next`/`prev` tokens).
- Module path changed from `github.com/GetStream/getstream-go/v5` to `github.com/GetStream/getstream-go/v5`.

### Added

- Full product coverage: Chat, Video, Moderation, and Feeds APIs are all supported in a single SDK.
- **Feeds**: activities, feeds, feed groups, follows, comments, reactions, collections, bookmarks, membership levels, feed views, and more.
- **Video**: calls, recordings, transcription, closed captions, SFU, call statistics, user feedback analytics, and more.
- **Moderation**: flags, review queue, moderation rules, config, appeals, moderation logs, and more.
- Push notification types, preferences, and templates.
- Webhook support: `WHEvent` envelope type for receiving webhook payloads, utility functions for decoding and verifying webhook signatures, and a full set of individual typed event structs for every event across all products (Chat, Video, Moderation, Feeds) usable as discriminated event types.
- Cursor-based pagination across all list endpoints.

## [3.8.0](https://github.com/GetStream/getstream-go/compare/v3.7.0...v3.8.0) (2026-02-03)

## [3.7.0](https://github.com/GetStream/getstream-go/compare/v3.6.0...v3.7.0) (2025-11-28)

## [3.6.0](https://github.com/GetStream/getstream-go/compare/v3.5.0...v3.6.0) (2025-11-18)

## [3.5.0](https://github.com/GetStream/getstream-go/compare/v3.4.0...v3.5.0) (2025-11-13)

## [3.4.0](https://github.com/GetStream/getstream-go/compare/v3.3.0...v3.4.0) (2025-11-12)

## [3.3.0](https://github.com/GetStream/getstream-go/compare/v3.2.0...v3.3.0) (2025-10-10)

## [3.2.0](https://github.com/GetStream/getstream-go/compare/v3.1.2...v3.2.0) (2025-09-30)

### [3.1.2](https://github.com/GetStream/getstream-go/compare/v3.1.1...v3.1.2) (2025-09-19)

### [3.1.1](https://github.com/GetStream/getstream-go/compare/v3.1.0...v3.1.1) (2025-09-02)


### Features

* add SendClosedCaption + other updates ([#45](https://github.com/GetStream/getstream-go/issues/45)) ([21e8050](https://github.com/GetStream/getstream-go/commit/21e8050fbffe283fe50b3b3dab562c3ff2511461))

## [3.1.0-feeds](https://github.com/GetStream/getstream-go/compare/v3.0.1...v3.1.0-feeds) (2025-08-25)

## [3.0.0-feeds](https://github.com/GetStream/getstream-go/compare/v3.0.1...v3.0.0-feeds) (2025-08-13)

### [3.0.1-feeds](https://github.com/GetStream/getstream-go/compare/v3.0.0...v3.0.1-feeds) (2025-08-13)

## [3.0.0-feeds](https://github.com/GetStream/getstream-go/compare/v3.0.1-feeds...v3.0.0-feeds) (2025-08-05)

## [2.1.0](https://github.com/GetStream/getstream-go/compare/v1.2.0...v2.1.0) (2025-05-06)

## [2.0.0](https://github.com/GetStream/getstream-go/compare/v1.2.0...v2.0.0) (2025-04-30)

## 1.2.0 (2025-02-10)

## 1.2.0 (2025-02-10)

## 1.1.0 (2025-01-13)

## 1.0.0 (2024-12-31)

### 0.0.1: Initial release of the package (2024-10-28)
