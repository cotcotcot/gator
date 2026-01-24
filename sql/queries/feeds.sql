-- name: CreateFeed :one
INSERT INTO feeds (id, created_at, updated_at, name, url, user_id)
VALUES (
    $1,
    $2,
    $3,
    $4,
    $5,
    $6
)
RETURNING *;
-- name: GetFeeds :many
SELECT feeds.id as id, 
	feeds.created_at as "creation date",
	feeds.updated_at as "udpate date",
	feeds.name as name,
	feeds.url as url,
	feeds.user_id as "user id",
	users.name as "user name"
FROM feeds
left join users
on feeds.user_id = users.id;
-- name: GetFeedsByUrl :one
SELECT feeds.id as id, 
	feeds.created_at as "creation date",
	feeds.updated_at as "udpate date",
	feeds.name as name,
	feeds.url as url,
	feeds.user_id as "user id",
	users.name as "user name"
FROM feeds
	left join users
		on feeds.user_id = users.id
WHERE feeds.url = $1;
