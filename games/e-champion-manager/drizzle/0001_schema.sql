CREATE TABLE `developer_identity` (
	`role_key` text PRIMARY KEY NOT NULL,
	`user_id` text NOT NULL
);
--> statement-breakpoint
CREATE TABLE `empire_receipts` (
	`user_id` text NOT NULL,
	`operation_id` text NOT NULL,
	`packet` text NOT NULL,
	`created_at` text NOT NULL,
	PRIMARY KEY(`user_id`, `operation_id`)
);
--> statement-breakpoint
ALTER TABLE `careers` ADD `mutation` text;