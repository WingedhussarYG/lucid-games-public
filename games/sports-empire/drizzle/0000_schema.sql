CREATE TABLE `empire_operations` (
	`id` text PRIMARY KEY NOT NULL,
	`owner` text NOT NULL,
	`game` text NOT NULL,
	`status` text NOT NULL,
	`request` text NOT NULL,
	`packet` text NOT NULL,
	`result` text,
	`created_at` text NOT NULL
);
--> statement-breakpoint
CREATE TABLE `empire_profiles` (
	`owner` text PRIMARY KEY NOT NULL,
	`revision` integer NOT NULL,
	`state` text NOT NULL,
	`mutation` text DEFAULT '' NOT NULL,
	`updated_at` text NOT NULL
);
