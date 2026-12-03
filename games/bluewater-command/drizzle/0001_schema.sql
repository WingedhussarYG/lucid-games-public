CREATE TABLE `pvp_rewards` (
	`room_id` text NOT NULL,
	`player_id` text NOT NULL,
	`token` text NOT NULL,
	`created_at` integer NOT NULL,
	PRIMARY KEY(`room_id`, `player_id`)
);
--> statement-breakpoint
CREATE TABLE `pvp_rooms` (
	`id` text PRIMARY KEY NOT NULL,
	`state` text NOT NULL,
	`status` text NOT NULL,
	`sandbox` integer NOT NULL,
	`tier` integer NOT NULL,
	`revision` integer DEFAULT 0 NOT NULL,
	`updated_at` integer NOT NULL,
	`mutation_token` text NOT NULL
);
--> statement-breakpoint
CREATE INDEX `idx_pvp_rooms_lobby` ON `pvp_rooms` (`status`,`sandbox`,`updated_at`);