CREATE TABLE `developer_identity` (
	`role_key` text PRIMARY KEY NOT NULL,
	`user_id` text NOT NULL
);
--> statement-breakpoint
CREATE UNIQUE INDEX `developer_identity_user_id_unique` ON `developer_identity` (`user_id`);