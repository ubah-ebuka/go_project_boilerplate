-- +goose Up
-- +goose StatementBegin
create table `notifications`(
    id bigint unsigned not null AUTO_INCREMENT,
    user_id bigint unsigned null,
    recipient varchar(255) not null,
    `type` enum('email', 'sms', 'push-notification') not null,
    `status` varchar(50) not null default 'pending',
    `data` json null,
    read_at timestamp null,
    created_at timestamp not null default CURRENT_TIMESTAMP,
    updated_at timestamp not null default CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    primary key (id),
    index notifications_recipient_type_index (recipient, `type`),
    index notifications_user_id_index (user_id),
    index notifications_type_index (`type`)
);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
drop table if exists notifications;
-- +goose StatementEnd
