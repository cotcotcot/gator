-- +goose UP

CREATE TABLE feeds(
	id UUID PRIMARY key,
	created_at timestamp not null,
	updated_at timestamp not null,
	name text unique not null,
	url text unique not null,
  	user_id UUID not null,
	CONSTRAINT fk_user_id
	foreign key(user_id)
	references users(id)
	on delete cascade
);

-- +goose DOWN
drop table feeds;
	
