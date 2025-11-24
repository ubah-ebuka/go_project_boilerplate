-- +goose Up
-- +goose StatementBegin
create table `user_activity_attempts` (
    id bigint unsigned not null AUTO_INCREMENT,
    user_id bigint unsigned not null,
    activity_type varchar(255) not null,
    attempts smallint not null default 0,
    max_attempts smallint not null,
    penalty_action varchar(255) null,
    created_at timestamp not null default CURRENT_TIMESTAMP,
    updated_at timestamp not null default CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    primary key (id),
    index user_activity_attempts_user_id_activity_type_index (user_id, activity_type)
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
drop table if exists user_activity_attempts;
-- +goose StatementEnd
