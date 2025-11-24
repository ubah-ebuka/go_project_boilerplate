-- +goose Up
-- +goose StatementBegin
CREATE table `users` (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    `type` ENUM('admin', 'customer') not null,
    first_name varchar(255) not null,
    last_name varchar(255) not null,
    email varchar(255) not null,
    phone varchar(20) not null,
    `password` varchar(255) not null,
    `status` ENUM('active', 'inactive', 'suspended', 'deleted', 'banned') not null,
    currency_code varchar(3) not null,
    email_verified_at timestamp null,
    phone_verified_at timestamp null,
    last_login_at timestamp null,
    created_at timestamp not null default CURRENT_TIMESTAMP,
    updated_at timestamp not null default CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    primary key (id),
    index users_email_type_status_index (`email`, `type`, `status`),
    unique key users_email_type_unique (`email`, `type`),
    unique key users_phone_type_unique (`phone`, `type`)
);
-- +goose StatementEnd

-- +goose StatementBegin
create table `otps` (
    id bigint unsigned not null AUTO_INCREMENT,
    user_id bigint unsigned not null,
    recipient varchar(255) not null,
    channel enum('email', 'sms', 'whatsapp') not null,
    action_type varchar(255) not null,
    token varchar(255) not null,
    attempts tinyint not null default 0,
    is_used boolean not null default false,
    expires_at timestamp not null,
    created_at timestamp not null default CURRENT_TIMESTAMP,
    updated_at timestamp not null default CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    primary key (id),
    index otps_recipient_action_type_is_used_index (recipient, action_type, is_used),
    index otps_user_id_action_type_is_used_index (user_id, action_type, is_used),
    index otps_expires_at_index (expires_at)
);
-- +goose StatementEnd

-- +goose StatementBegin
create table `roles` (
    id bigint unsigned not null AUTO_INCREMENT,
    `name` varchar(255) not null,
    identifier varchar(255) not null,
    `type` ENUM('admin', 'customer') not null,
    `description` text not null,
    created_at timestamp not null default CURRENT_TIMESTAMP,
    updated_at timestamp not null default CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    primary key (id),
    unique key roles_identifier_unique (identifier),
    index roles_type_index (`type`),
    index roles_identifier_type_index (identifier, `type`)
);
-- +goose StatementEnd

-- +goose StatementBegin
create table `user_roles` (
    id bigint unsigned not null AUTO_INCREMENT,
    user_id bigint unsigned not null,
    role_id bigint unsigned not null,
    created_at timestamp not null default CURRENT_TIMESTAMP,
    updated_at timestamp not null default CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    primary key (id),
    unique key user_roles_user_id_role_id_unique (user_id, role_id)
);
-- +goose StatementEnd

-- +goose StatementBegin
create table `permissions` (
    id bigint unsigned not null AUTO_INCREMENT,
    `name` varchar(255) not null,
    identifier varchar(255) not null,
    `type` ENUM('admin', 'customer') not null,
    `description` text not null,
    created_at timestamp not null default CURRENT_TIMESTAMP,
    updated_at timestamp not null default CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    primary key (id),
    unique key permissions_identifier_unique (identifier),
    index permissions_type_index (`type`),
    index permissions_identifier_type_index (identifier, `type`)
);
-- +goose StatementEnd

-- +goose StatementBegin
create table `role_permissions` (
    id bigint unsigned not null AUTO_INCREMENT,
    role_id bigint unsigned not null,
    permission_id bigint unsigned not null,
    created_at timestamp not null default CURRENT_TIMESTAMP,
    updated_at timestamp not null default CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    primary key (id),
    unique key role_permissions_role_id_permission_id_unique (role_id, permission_id)
);
-- +goose StatementEnd

-- +goose StatementBegin
create table `user_permissions` (
    id bigint unsigned not null AUTO_INCREMENT,
    user_id bigint unsigned not null,
    permission_id bigint unsigned not null,
    created_at timestamp not null default CURRENT_TIMESTAMP,
    updated_at timestamp not null default CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    primary key (id),
    unique key user_permissions_user_id_permission_id_unique (user_id, permission_id)
);
-- +goose StatementEnd

-- +goose StatementBegin
create table `sessions` (
    id bigint unsigned not null AUTO_INCREMENT,
    user_id bigint unsigned null,
    ip_address varchar(45) null,
    user_agent text null,
    payload LONGTEXT not null,
    last_activity int not null,
    primary key (id),
    index sessions_user_id_index (user_id),
    index sessions_last_activity_index (last_activity)
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
drop table if exists users;
-- +goose StatementEnd

-- +goose StatementBegin
drop table if exists otps;
-- +goose StatementEnd

-- +goose StatementBegin
drop table if exists roles;
-- +goose StatementEnd

-- +goose StatementBegin
drop table if exists permissions;
-- +goose StatementEnd

-- +goose StatementBegin
drop table if exists role_permissions;
-- +goose StatementEnd

-- +goose StatementBegin
drop table if exists user_permissions;
-- +goose StatementEnd

-- +goose StatementBegin
drop table if exists `sessions`;
-- +goose StatementEnd
