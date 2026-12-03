CREATE TABLE `career_saves` (
	`owner_id` text NOT NULL,
	`slot` integer NOT NULL,
	`revision` text NOT NULL,
	`object_key` text NOT NULL,
	`summary` text NOT NULL,
	`created_at` text NOT NULL,
	`updated_at` text NOT NULL,
	PRIMARY KEY(`owner_id`, `slot`),
	CONSTRAINT "five_slots_only" CHECK("career_saves"."slot" BETWEEN 1 AND 5)
);
--> statement-breakpoint
CREATE TABLE `developer_identity` (
	`role_key` text PRIMARY KEY NOT NULL,
	`user_id` text NOT NULL
);
--> statement-breakpoint
CREATE UNIQUE INDEX `developer_identity_user_id_unique` ON `developer_identity` (`user_id`);