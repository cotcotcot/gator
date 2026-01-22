-- +goose UP

CREATE TABLE users(
	id UUID PRIMARY key,
	created_at timestamp not null,
	updated_at timestamp not null,
	name text unique not null
);

-- +goose DOWN
drop table users;
	
