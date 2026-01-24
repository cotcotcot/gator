-- name: CreateFeedFollow :one
WITH inserted_feed_follow AS (
  INSERT INTO feed_follow (id, created_at, updated_at, user_id, feed_id)
  VALUES (
    $1,
    $2,
    $3,
    $4,
    $5
  )
  RETURNING *
)
SELECT inserted_feed_follow.id as id, 
	inserted_feed_follow.created_at as "creation date",
	inserted_feed_follow.updated_at as "udpate date",
	inserted_feed_follow.user_id as "user id",
	inserted_feed_follow.feed_id as "feed id",
	feeds.name as name,
	users.name as "user name"
FROM inserted_feed_follow
	inner join users
		on inserted_feed_follow.user_id = users.id
	inner join feeds
		on inserted_feed_follow.feed_id = feeds.id;
-- name: GetFeedFollowsForUser :many
SELECT feed_follow.id as id, 
	feed_follow.created_at as "creation date",
	feed_follow.updated_at as "udpate date",
	feed_follow.user_id as "user id",
	feed_follow.feed_id as "feed id",
	feeds.name as name,
	users.name as "user name"
FROM feed_follow
	left join users
		on feed_follow.user_id = users.id
	left join feeds
		on feed_follow.feed_id = feeds.id
WHERE feed_follow.user_id = $1;
