drop table if exists users;
create table users (
    id bigint unsigned auto_increment primary key,
    name varchar(50) not null,
    dob date not null
);