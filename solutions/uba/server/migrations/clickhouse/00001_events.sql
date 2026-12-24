-- Demo wide event table for the UBA solution. The shape follows the Umami
-- website_event wide table: one row per event, with visitor, session and the
-- page/source/browser/geo dimensions already denormalized. Every later file
-- uses NNNNN_description.sql naming.
-- +goose NO TRANSACTION
-- +goose Up

CREATE DATABASE IF NOT EXISTS uba;

CREATE TABLE IF NOT EXISTS uba.events
(
    -- identity
    event_id UUID,
    site_id LowCardinality(String),
    visitor_id String,
    session_id String,
    -- event taxonomy
    event_type LowCardinality(String), -- pageview | event
    event_name String,                 -- custom event name, empty for pageviews
    ts DateTime('UTC'),
    -- page
    url_path String,
    url_query String,
    page_title String,
    -- acquisition
    referrer_domain String,
    utm_source LowCardinality(String),
    utm_medium LowCardinality(String),
    utm_campaign String,
    -- client
    browser LowCardinality(String),
    os LowCardinality(String),
    device LowCardinality(String),
    screen LowCardinality(String),
    language LowCardinality(String),
    -- geo
    country LowCardinality(String),
    region LowCardinality(String),
    city String
)
ENGINE = MergeTree
PARTITION BY toYYYYMM(ts)
ORDER BY (site_id, toStartOfHour(ts), session_id, ts)
SETTINGS index_granularity = 8192;