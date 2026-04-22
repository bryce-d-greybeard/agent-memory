CREATE TABLE canonical_records (
    record_id TEXT PRIMARY KEY,
    record_kind TEXT NOT NULL,
    source_id TEXT NOT NULL,
    source_type TEXT NOT NULL,
    content TEXT NOT NULL,
    provenance_origin TEXT NOT NULL,
    provenance_trace TEXT NOT NULL,
    metadata_json TEXT NOT NULL DEFAULT '{}',
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

CREATE TABLE derived_segments (
    segment_id TEXT PRIMARY KEY,
    record_id TEXT NOT NULL REFERENCES canonical_records(record_id),
    ordinal INTEGER NOT NULL,
    token_start INTEGER NOT NULL,
    token_end INTEGER NOT NULL,
    content TEXT NOT NULL
);

CREATE TABLE retrieval_groups (
    group_id TEXT PRIMARY KEY,
    label TEXT NOT NULL,
    group_kind TEXT NOT NULL,
    centroid_ref TEXT NOT NULL DEFAULT ''
);

CREATE TABLE group_memberships (
    group_id TEXT NOT NULL REFERENCES retrieval_groups(group_id),
    record_id TEXT NOT NULL REFERENCES canonical_records(record_id),
    role TEXT NOT NULL DEFAULT '',
    PRIMARY KEY (group_id, record_id)
);

CREATE TABLE group_bridges (
    from_group_id TEXT NOT NULL REFERENCES retrieval_groups(group_id),
    to_group_id TEXT NOT NULL REFERENCES retrieval_groups(group_id),
    reason TEXT NOT NULL DEFAULT '',
    weight DOUBLE PRECISION NOT NULL DEFAULT 0,
    PRIMARY KEY (from_group_id, to_group_id)
);
