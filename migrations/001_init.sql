-- Production adapter migration: datasets, jobs, artifacts and optimistic versions.
CREATE TABLE IF NOT EXISTS raster_datasets (id TEXT PRIMARY KEY, name TEXT NOT NULL, content_digest TEXT NOT NULL, version BIGINT NOT NULL DEFAULT 0);
CREATE TABLE IF NOT EXISTS raster_jobs (id TEXT PRIMARY KEY, dataset_id TEXT NOT NULL, status TEXT NOT NULL, version BIGINT NOT NULL DEFAULT 0);
