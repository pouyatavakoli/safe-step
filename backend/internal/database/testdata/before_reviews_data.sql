-- One row of every kind that a site could have before reviews.
INSERT INTO users (id, email, password_hash, display_name, bio, avatar_url, is_verified, is_admin, is_owner, post_karma, comment_karma, trust_score, created_at, updated_at, deleted_at) VALUES
    (1, 'owner@example.test', 'hash', 'Owner', '', '', true, true, true, 0, 0, 1, '2025-01-01Z', '2025-01-01Z', NULL),
    (2, 'sara@example.test', 'hash', 'Sara', '', '', true, false, NULL, 4, 1, 1.5, '2025-01-01Z', '2025-01-01Z', NULL),
    (3, 'deleted-3', '', '', '', '', false, false, NULL, 0, 0, 1, '2025-01-01Z', '2025-01-01Z', '2025-06-01Z');
INSERT INTO cities (id, name, slug, status, created_at) VALUES (1, 'Tehran', 'tehran', 'open', '2025-01-01Z');
INSERT INTO neighborhoods (id, city_id, name, slug, status, description, created_at, updated_at) VALUES
    (1, 1, 'Darband', 'darband', 'open', '', '2025-01-01Z', '2025-01-01Z'),
    (2, 1, 'Tajrish', 'tajrish', 'locked', '', '2025-01-01Z', '2025-01-01Z');

INSERT INTO ratings (user_id, neighborhood_id, overall, day_safety, night_safety, theft_risk, solo_comfort, familiarity, created_at, updated_at) VALUES
    (2, 1, 4, 5, 2, 1, 3, 3, '2025-02-01Z', '2025-03-01Z'),
    (1, 1, 1, 1, 1, 5, 1, 1, '2025-02-02Z', '2025-02-02Z'),
    (2, 2, 3, 3, 4, 3, 2, 2, '2025-02-03Z', '2025-02-03Z');
INSERT INTO neighborhood_scores (neighborhood_id, overall, day, night, theft_safety, solo_comfort, confidence, rating_count, computed_at) VALUES
    (1, NULL, NULL, NULL, NULL, NULL, 0.2, 2, '2025-03-01Z');

INSERT INTO safety_dimensions (id, key, label, is_required, is_active, sort_order) VALUES
    (1, 'when', 'When does it happen?', false, false, 2),
    (2, 'what', 'What is the problem?', true, true, 1);
INSERT INTO safety_options (id, dimension_id, key, label, is_active, sort_order) VALUES
    (1, 1, 'night', 'After dark', true, 1),
    (2, 2, 'theft', 'Theft or pickpocketing', false, 1);

INSERT INTO contents (id, kind, author_id, neighborhood_id, parent_id, root_id, depth, title, body, url, status, upvotes, downvotes, score, edited_at, created_at, updated_at) VALUES
    (10, 'post', 2, 1, NULL, NULL, 0, 'A post', 'Text of the post', 'https://example.test/post', 'visible', 3, 1, 2, '2025-02-11Z', '2025-02-10Z', '2025-02-11Z'),
    (11, 'review', 2, 1, NULL, NULL, 0, 'A review', '', '', 'visible', 0, 0, 0, NULL, '2025-02-10Z', '2025-02-10Z'),
    (12, 'tip', 2, 1, NULL, NULL, 0, 'A tip', 'Take the metro', '', 'visible', 0, 0, 0, NULL, '2025-02-10Z', '2025-02-10Z'),
    (13, 'photo', 2, 1, NULL, NULL, 0, '', '', 'https://example.test/photo.jpg', 'visible', 0, 0, 0, NULL, '2025-02-10Z', '2025-02-10Z'),
    (14, 'note', 2, 1, NULL, NULL, 0, '', E'Near the\nstation?', '', 'visible', 1, 0, 1, NULL, '2025-02-10Z', '2025-02-10Z'),
    (15, 'note', 3, 1, NULL, NULL, 0, '', '', '', 'visible', 0, 0, 0, NULL, '2025-02-10Z', '2025-02-10Z'),
    (16, 'note', 2, 1, NULL, NULL, 0, '', 'Removed text', '', 'removed', 0, 0, 0, NULL, '2025-02-10Z', '2025-02-12Z'),
    (17, 'note', 2, 1, NULL, NULL, 0, '', '', '', 'deleted', 0, 0, 0, NULL, '2025-02-10Z', '2025-02-12Z'),
    (18, 'photo', 2, 2, NULL, NULL, 0, 'Gone', '', 'https://example.test/gone.jpg', 'removed', 0, 0, 0, NULL, '2025-02-10Z', '2025-02-12Z'),
    (19, 'post', 2, 1, NULL, NULL, 0, '', '', '', 'deleted', 0, 0, 0, NULL, '2025-02-10Z', '2025-02-12Z');
INSERT INTO contents (id, kind, author_id, neighborhood_id, parent_id, root_id, depth, title, body, url, status, upvotes, downvotes, score, created_at, updated_at) VALUES
    (20, 'comment', 1, 1, 14, 14, 1, '', 'A reply', '', 'visible', 0, 0, 0, '2025-02-13Z', '2025-02-13Z'),
    (21, 'comment', 2, 1, 20, 14, 2, '', 'A reply to it', '', 'visible', 0, 0, 0, '2025-02-14Z', '2025-02-14Z');
INSERT INTO safety_note_values (content_id, dimension_id, option_id) VALUES
    (14, 1, 1), (14, 2, 2), (15, 2, 2), (16, 2, 2), (17, 2, 2);

INSERT INTO content_votes (user_id, content_id, value, created_at, updated_at) VALUES
    (1, 10, 1, '2025-02-12Z', '2025-02-12Z'),
    (1, 14, 1, '2025-02-12Z', '2025-02-12Z');
INSERT INTO reports (id, reporter_id, content_id, target_user_id, reason, details, status, created_at) VALUES
    (1, 1, 14, NULL, 'spam', '', 'open', '2025-02-15Z'),
    (2, 1, 17, NULL, 'spam', '', 'dismissed', '2025-02-15Z'),
    (3, 1, NULL, 2, 'spam', '', 'open', '2025-02-15Z');
INSERT INTO moderation_actions (id, actor_id, action, content_id, reason, created_at) VALUES
    (1, 1, 'remove_content', 16, 'because', '2025-02-12Z');
INSERT INTO notifications (id, user_id, actor_id, kind, is_read, content_id, text, created_at) VALUES
    (1, 2, 1, 'reply', false, 20, '', '2025-02-13Z');
INSERT INTO permissions (id, key, description, created_at, updated_at) VALUES
    (1, 'safety.manage', 'Manage safety dimensions and options', '2025-01-01Z', '2025-01-01Z');
INSERT INTO scoring_settings (key, value, description, updated_at) VALUES
    ('min_ratings', 7, 'Ratings needed before a neighbourhood shows a score', '2025-01-01Z'),
    ('half_life_days', 90, 'Days until a rating counts half as much', '2025-01-01Z'),
    ('min_confirmations', 4, 'Supporters minus opposers needed to confirm a safety warning', '2025-01-01Z');

SELECT setval('users_id_seq', 100), setval('contents_id_seq', 100), setval('neighborhoods_id_seq', 100);
