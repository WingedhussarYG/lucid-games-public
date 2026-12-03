CREATE TABLE `trade_routes` (
	`version` integer NOT NULL,
	`origin` integer NOT NULL,
	`destination` integer NOT NULL,
	`km` integer NOT NULL,
	PRIMARY KEY(`version`, `origin`, `destination`)
);
--> statement-breakpoint
CREATE INDEX `trade_routes_destination` ON `trade_routes` (`version`,`destination`);