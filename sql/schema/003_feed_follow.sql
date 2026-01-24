-- +goose UP

ALTER TABLE feeds
DROP CONSTRAINT IF EXISTS fk_user_id;

ALTER TABLE feeds
ADD CONSTRAINT fk_feeds_user_id
FOREIGN KEY (user_id)
REFERENCES users(id)
ON DELETE CASCADE;

CREATE TABLE feed_follow(
	id UUID PRIMARY key,
	created_at timestamp not null,
	updated_at timestamp not null,
  	user_id UUID not null,
  	feed_id UUID not null,
	CONSTRAINT fk_feed_follow_user_id
	foreign key(user_id)
	references users(id)
	on delete cascade,
	CONSTRAINT fk_feed_follow_feed_id
	foreign key(feed_id)
	references feeds(id)
	on delete cascade
);

-- +goose DOWN
drop table feeds;
	
