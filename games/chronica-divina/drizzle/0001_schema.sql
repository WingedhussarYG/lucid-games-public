CREATE TABLE `pvp_memberships` (
	`user_id` text PRIMARY KEY NOT NULL,
	`room_id` text NOT NULL
);
--> statement-breakpoint
CREATE INDEX `idx_pvp_memberships_room` ON `pvp_memberships` (`room_id`);--> statement-breakpoint
CREATE TABLE `pvp_rooms` (
	`id` text PRIMARY KEY NOT NULL,
	`status` text NOT NULL,
	`state` text NOT NULL,
	`revision` integer DEFAULT 0 NOT NULL,
	`mutation` text NOT NULL,
	`created_at` integer NOT NULL,
	`updated_at` integer NOT NULL
);
--> statement-breakpoint
CREATE INDEX `idx_pvp_rooms_status_updated` ON `pvp_rooms` (`status`,`updated_at`);