-- The schema right before ratings, notes, tips, photos and posts became reviews.
-- pg_dump wrote it from a database that the code of that time had migrated.
CREATE TABLE public.admin_applications (
    id bigint NOT NULL,
    user_id bigint NOT NULL,
    message character varying(1000) NOT NULL,
    karma_at_apply integer NOT NULL,
    status text DEFAULT 'pending'::text NOT NULL,
    decided_by_id bigint,
    decided_at timestamp with time zone,
    created_at timestamp with time zone NOT NULL,
    CONSTRAINT chk_admin_applications_status CHECK ((status = ANY (ARRAY['pending'::text, 'approved'::text, 'rejected'::text])))
);
CREATE SEQUENCE public.admin_applications_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;
ALTER SEQUENCE public.admin_applications_id_seq OWNED BY public.admin_applications.id;
CREATE TABLE public.admin_grants (
    id bigint NOT NULL,
    admin_id bigint NOT NULL,
    permission_id bigint NOT NULL,
    city_id bigint,
    granted_by_id bigint NOT NULL,
    granted_at timestamp with time zone NOT NULL,
    revoked_at timestamp with time zone
);
CREATE SEQUENCE public.admin_grants_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;
ALTER SEQUENCE public.admin_grants_id_seq OWNED BY public.admin_grants.id;
CREATE TABLE public.bans (
    id bigint NOT NULL,
    user_id bigint NOT NULL,
    issued_by_id bigint NOT NULL,
    reason character varying(300) NOT NULL,
    starts_at timestamp with time zone NOT NULL,
    ends_at timestamp with time zone,
    lifted_at timestamp with time zone,
    scores_refreshed_at timestamp with time zone
);
CREATE SEQUENCE public.bans_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;
ALTER SEQUENCE public.bans_id_seq OWNED BY public.bans.id;
CREATE TABLE public.cat_events (
    id bigint NOT NULL,
    cat_id bigint NOT NULL,
    what text NOT NULL,
    by_id bigint NOT NULL,
    text character varying(300) NOT NULL,
    created_at timestamp with time zone NOT NULL,
    CONSTRAINT chk_cat_events_what CHECK ((what = ANY (ARRAY['changed'::text, 'hidden'::text, 'shown'::text])))
);
CREATE SEQUENCE public.cat_events_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;
ALTER SEQUENCE public.cat_events_id_seq OWNED BY public.cat_events.id;
CREATE TABLE public.cat_prices (
    breed text NOT NULL,
    weekly_price bigint NOT NULL,
    CONSTRAINT chk_cat_prices_breed CHECK ((breed = ANY (ARRAY['lotus'::text, 'lion'::text, 'griffin'::text, 'immortal'::text, 'scribe'::text, 'ibex'::text, 'courier'::text, 'gardener'::text]))),
    CONSTRAINT chk_cat_prices_weekly_price CHECK (((weekly_price >= 1000) AND (weekly_price <= 50000000)))
);
CREATE TABLE public.cats (
    id bigint NOT NULL,
    owner_id bigint NOT NULL,
    breed text NOT NULL,
    name character varying(20) NOT NULL,
    neighborhood_id bigint NOT NULL,
    activity text NOT NULL,
    anonymous boolean DEFAULT false NOT NULL,
    ends_at timestamp with time zone,
    hidden_reason character varying(300),
    warned boolean DEFAULT false NOT NULL,
    created_at timestamp with time zone NOT NULL,
    updated_at timestamp with time zone NOT NULL,
    CONSTRAINT chk_cats_activity CHECK ((activity = ANY (ARRAY['sleep'::text, 'walk'::text, 'groom'::text, 'play'::text, 'guard'::text]))),
    CONSTRAINT chk_cats_breed CHECK ((breed = ANY (ARRAY['lotus'::text, 'lion'::text, 'griffin'::text, 'immortal'::text, 'scribe'::text, 'ibex'::text, 'courier'::text, 'gardener'::text])))
);
CREATE SEQUENCE public.cats_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;
ALTER SEQUENCE public.cats_id_seq OWNED BY public.cats.id;
CREATE TABLE public.cities (
    id bigint NOT NULL,
    name character varying(100) NOT NULL,
    slug character varying(100) NOT NULL,
    status text DEFAULT 'locked'::text NOT NULL,
    center_lat double precision,
    center_lng double precision,
    created_at timestamp with time zone NOT NULL,
    CONSTRAINT chk_cities_status CHECK ((status = ANY (ARRAY['open'::text, 'locked'::text])))
);
CREATE SEQUENCE public.cities_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;
ALTER SEQUENCE public.cities_id_seq OWNED BY public.cities.id;
CREATE TABLE public.content_votes (
    user_id bigint NOT NULL,
    content_id bigint NOT NULL,
    value smallint NOT NULL,
    created_at timestamp with time zone NOT NULL,
    updated_at timestamp with time zone NOT NULL,
    CONSTRAINT chk_content_votes_value CHECK ((value = ANY (ARRAY['-1'::integer, 1])))
);
CREATE TABLE public.contents (
    id bigint NOT NULL,
    kind text NOT NULL,
    author_id bigint NOT NULL,
    neighborhood_id bigint NOT NULL,
    parent_id bigint,
    root_id bigint,
    depth integer NOT NULL,
    title character varying(200) NOT NULL,
    body text NOT NULL,
    url character varying(500) NOT NULL,
    status text DEFAULT 'visible'::text NOT NULL,
    upvotes integer NOT NULL,
    downvotes integer NOT NULL,
    score integer NOT NULL,
    edited_at timestamp with time zone,
    created_at timestamp with time zone NOT NULL,
    updated_at timestamp with time zone NOT NULL,
    CONSTRAINT chk_contents_kind CHECK ((kind = ANY (ARRAY['post'::text, 'review'::text, 'tip'::text, 'note'::text, 'photo'::text, 'comment'::text]))),
    CONSTRAINT chk_contents_parent_id CHECK (((kind = 'comment'::text) = (parent_id IS NOT NULL))),
    CONSTRAINT chk_contents_root_id CHECK (((parent_id IS NOT NULL) = (root_id IS NOT NULL))),
    CONSTRAINT chk_contents_status CHECK ((status = ANY (ARRAY['visible'::text, 'removed'::text, 'deleted'::text])))
);
CREATE SEQUENCE public.contents_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;
ALTER SEQUENCE public.contents_id_seq OWNED BY public.contents.id;
CREATE TABLE public.donations (
    id bigint NOT NULL,
    user_id bigint NOT NULL,
    kind text NOT NULL,
    status text DEFAULT 'pending'::text NOT NULL,
    amount bigint NOT NULL,
    days integer,
    anonymous boolean DEFAULT false NOT NULL,
    cat_id bigint,
    created_at timestamp with time zone NOT NULL,
    finished_at timestamp with time zone,
    deleted_at timestamp with time zone,
    deleted_by_id bigint,
    delete_reason character varying(300),
    CONSTRAINT chk_donations_amount CHECK ((amount > 0)),
    CONSTRAINT chk_donations_days_match_kind CHECK ((((kind = 'gift'::text) AND (days IS NULL)) OR ((kind <> 'gift'::text) AND (days IS NOT NULL) AND (days = ANY (ARRAY[7, 30, 90]))))),
    CONSTRAINT chk_donations_delete_columns_all_or_none CHECK ((((deleted_at IS NULL) AND (deleted_by_id IS NULL) AND (delete_reason IS NULL)) OR ((deleted_at IS NOT NULL) AND (deleted_by_id IS NOT NULL) AND (delete_reason IS NOT NULL)))),
    CONSTRAINT chk_donations_gift_has_no_cat CHECK (((kind <> 'gift'::text) OR (cat_id IS NULL))),
    CONSTRAINT chk_donations_kind CHECK ((kind = ANY (ARRAY['gift'::text, 'cat'::text, 'extend'::text]))),
    CONSTRAINT chk_donations_status CHECK ((status = ANY (ARRAY['pending'::text, 'paid'::text, 'cancelled'::text, 'failed'::text])))
);
CREATE SEQUENCE public.donations_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;
ALTER SEQUENCE public.donations_id_seq OWNED BY public.donations.id;
CREATE TABLE public.moderation_actions (
    id bigint NOT NULL,
    actor_id bigint NOT NULL,
    action character varying(30) NOT NULL,
    content_id bigint,
    target_user_id bigint,
    city_id bigint,
    neighborhood_id bigint,
    reason character varying(300) NOT NULL,
    created_at timestamp with time zone NOT NULL
);
CREATE SEQUENCE public.moderation_actions_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;
ALTER SEQUENCE public.moderation_actions_id_seq OWNED BY public.moderation_actions.id;
CREATE TABLE public.neighborhood_scores (
    neighborhood_id bigint NOT NULL,
    overall double precision,
    day double precision,
    night double precision,
    theft_safety double precision,
    solo_comfort double precision,
    confidence double precision NOT NULL,
    rating_count integer NOT NULL,
    computed_at timestamp with time zone NOT NULL
);
CREATE TABLE public.neighborhoods (
    id bigint NOT NULL,
    city_id bigint NOT NULL,
    name character varying(100) NOT NULL,
    slug character varying(100) NOT NULL,
    status text DEFAULT 'open'::text NOT NULL,
    description text NOT NULL,
    boundary jsonb,
    created_at timestamp with time zone NOT NULL,
    updated_at timestamp with time zone NOT NULL,
    CONSTRAINT chk_neighborhoods_status CHECK ((status = ANY (ARRAY['open'::text, 'locked'::text])))
);
CREATE SEQUENCE public.neighborhoods_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;
ALTER SEQUENCE public.neighborhoods_id_seq OWNED BY public.neighborhoods.id;
CREATE TABLE public.notifications (
    id bigint NOT NULL,
    user_id bigint NOT NULL,
    actor_id bigint,
    kind text NOT NULL,
    is_read boolean DEFAULT false NOT NULL,
    content_id bigint,
    neighborhood_id bigint,
    text character varying(300) NOT NULL,
    created_at timestamp with time zone NOT NULL,
    CONSTRAINT chk_notifications_kind CHECK ((kind = ANY (ARRAY['reply'::text, 'post_removed'::text, 'report_upheld'::text, 'report_dismissed'::text, 'donation_deleted'::text, 'cat_changed'::text, 'cat_hidden'::text, 'cat_leaving'::text, 'application_approved'::text, 'application_rejected'::text])))
);
CREATE SEQUENCE public.notifications_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;
ALTER SEQUENCE public.notifications_id_seq OWNED BY public.notifications.id;
CREATE TABLE public.permissions (
    id bigint NOT NULL,
    key character varying(40) NOT NULL,
    description character varying(200) NOT NULL,
    created_at timestamp with time zone NOT NULL,
    updated_at timestamp with time zone NOT NULL
);
CREATE SEQUENCE public.permissions_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;
ALTER SEQUENCE public.permissions_id_seq OWNED BY public.permissions.id;
CREATE TABLE public.ratings (
    user_id bigint NOT NULL,
    neighborhood_id bigint NOT NULL,
    overall smallint NOT NULL,
    day_safety smallint NOT NULL,
    night_safety smallint NOT NULL,
    theft_risk smallint NOT NULL,
    solo_comfort smallint NOT NULL,
    familiarity smallint NOT NULL,
    created_at timestamp with time zone NOT NULL,
    updated_at timestamp with time zone NOT NULL,
    CONSTRAINT chk_ratings_day_safety CHECK (((day_safety >= 1) AND (day_safety <= 5))),
    CONSTRAINT chk_ratings_familiarity CHECK (((familiarity >= 1) AND (familiarity <= 3))),
    CONSTRAINT chk_ratings_night_safety CHECK (((night_safety >= 1) AND (night_safety <= 5))),
    CONSTRAINT chk_ratings_overall CHECK (((overall >= 1) AND (overall <= 5))),
    CONSTRAINT chk_ratings_solo_comfort CHECK (((solo_comfort >= 1) AND (solo_comfort <= 5))),
    CONSTRAINT chk_ratings_theft_risk CHECK (((theft_risk >= 1) AND (theft_risk <= 5)))
);
CREATE TABLE public.reports (
    id bigint NOT NULL,
    reporter_id bigint NOT NULL,
    content_id bigint,
    target_user_id bigint,
    cat_id bigint,
    reason character varying(100) NOT NULL,
    details character varying(500) NOT NULL,
    status text DEFAULT 'open'::text NOT NULL,
    resolved_by_id bigint,
    resolved_at timestamp with time zone,
    created_at timestamp with time zone NOT NULL,
    CONSTRAINT chk_reports_one_thing CHECK ((num_nonnulls(content_id, target_user_id, cat_id) = 1)),
    CONSTRAINT chk_reports_status CHECK ((status = ANY (ARRAY['open'::text, 'upheld'::text, 'dismissed'::text])))
);
CREATE SEQUENCE public.reports_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;
ALTER SEQUENCE public.reports_id_seq OWNED BY public.reports.id;
CREATE TABLE public.safety_dimensions (
    id bigint NOT NULL,
    key character varying(40) NOT NULL,
    label character varying(60) NOT NULL,
    is_required boolean NOT NULL,
    is_active boolean NOT NULL,
    sort_order integer NOT NULL
);
CREATE SEQUENCE public.safety_dimensions_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;
ALTER SEQUENCE public.safety_dimensions_id_seq OWNED BY public.safety_dimensions.id;
CREATE TABLE public.safety_note_values (
    content_id bigint NOT NULL,
    dimension_id bigint NOT NULL,
    option_id bigint NOT NULL
);
CREATE TABLE public.safety_options (
    id bigint NOT NULL,
    dimension_id bigint NOT NULL,
    key character varying(40) NOT NULL,
    label character varying(60) NOT NULL,
    is_active boolean NOT NULL,
    sort_order integer NOT NULL
);
CREATE SEQUENCE public.safety_options_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;
ALTER SEQUENCE public.safety_options_id_seq OWNED BY public.safety_options.id;
CREATE TABLE public.scoring_settings (
    key character varying(50) NOT NULL,
    value double precision NOT NULL,
    description character varying(200) NOT NULL,
    updated_at timestamp with time zone NOT NULL
);
CREATE TABLE public.sessions (
    id bigint NOT NULL,
    user_id bigint NOT NULL,
    token_hash character varying(64) NOT NULL,
    expires_at timestamp with time zone NOT NULL,
    created_at timestamp with time zone NOT NULL
);
CREATE SEQUENCE public.sessions_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;
ALTER SEQUENCE public.sessions_id_seq OWNED BY public.sessions.id;
CREATE TABLE public.user_cities (
    user_id bigint NOT NULL,
    city_id bigint NOT NULL,
    relationship text NOT NULL,
    CONSTRAINT chk_user_cities_relationship CHECK ((relationship = ANY (ARRAY['resident'::text, 'frequent_visitor'::text, 'tourist'::text])))
);
CREATE TABLE public.user_tokens (
    id bigint NOT NULL,
    user_id bigint NOT NULL,
    token_hash character varying(64) NOT NULL,
    purpose text NOT NULL,
    expires_at timestamp with time zone NOT NULL,
    used_at timestamp with time zone,
    created_at timestamp with time zone NOT NULL,
    CONSTRAINT chk_user_tokens_purpose CHECK ((purpose = ANY (ARRAY['password_reset'::text, 'email_verify'::text])))
);
CREATE SEQUENCE public.user_tokens_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;
ALTER SEQUENCE public.user_tokens_id_seq OWNED BY public.user_tokens.id;
CREATE TABLE public.users (
    id bigint NOT NULL,
    email character varying(254) NOT NULL,
    password_hash text NOT NULL,
    display_name character varying(60) NOT NULL,
    bio character varying(500) NOT NULL,
    avatar_url character varying(500) NOT NULL,
    is_verified boolean NOT NULL,
    is_admin boolean DEFAULT false NOT NULL,
    is_owner boolean,
    appointed_by_id bigint,
    appointed_at timestamp with time zone,
    removed_at timestamp with time zone,
    post_karma integer NOT NULL,
    comment_karma integer NOT NULL,
    trust_score double precision DEFAULT 1 NOT NULL,
    created_at timestamp with time zone NOT NULL,
    updated_at timestamp with time zone NOT NULL,
    deleted_at timestamp with time zone
);
CREATE SEQUENCE public.users_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;
ALTER SEQUENCE public.users_id_seq OWNED BY public.users.id;
ALTER TABLE ONLY public.admin_applications ALTER COLUMN id SET DEFAULT nextval('public.admin_applications_id_seq'::regclass);
ALTER TABLE ONLY public.admin_grants ALTER COLUMN id SET DEFAULT nextval('public.admin_grants_id_seq'::regclass);
ALTER TABLE ONLY public.bans ALTER COLUMN id SET DEFAULT nextval('public.bans_id_seq'::regclass);
ALTER TABLE ONLY public.cat_events ALTER COLUMN id SET DEFAULT nextval('public.cat_events_id_seq'::regclass);
ALTER TABLE ONLY public.cats ALTER COLUMN id SET DEFAULT nextval('public.cats_id_seq'::regclass);
ALTER TABLE ONLY public.cities ALTER COLUMN id SET DEFAULT nextval('public.cities_id_seq'::regclass);
ALTER TABLE ONLY public.contents ALTER COLUMN id SET DEFAULT nextval('public.contents_id_seq'::regclass);
ALTER TABLE ONLY public.donations ALTER COLUMN id SET DEFAULT nextval('public.donations_id_seq'::regclass);
ALTER TABLE ONLY public.moderation_actions ALTER COLUMN id SET DEFAULT nextval('public.moderation_actions_id_seq'::regclass);
ALTER TABLE ONLY public.neighborhoods ALTER COLUMN id SET DEFAULT nextval('public.neighborhoods_id_seq'::regclass);
ALTER TABLE ONLY public.notifications ALTER COLUMN id SET DEFAULT nextval('public.notifications_id_seq'::regclass);
ALTER TABLE ONLY public.permissions ALTER COLUMN id SET DEFAULT nextval('public.permissions_id_seq'::regclass);
ALTER TABLE ONLY public.reports ALTER COLUMN id SET DEFAULT nextval('public.reports_id_seq'::regclass);
ALTER TABLE ONLY public.safety_dimensions ALTER COLUMN id SET DEFAULT nextval('public.safety_dimensions_id_seq'::regclass);
ALTER TABLE ONLY public.safety_options ALTER COLUMN id SET DEFAULT nextval('public.safety_options_id_seq'::regclass);
ALTER TABLE ONLY public.sessions ALTER COLUMN id SET DEFAULT nextval('public.sessions_id_seq'::regclass);
ALTER TABLE ONLY public.user_tokens ALTER COLUMN id SET DEFAULT nextval('public.user_tokens_id_seq'::regclass);
ALTER TABLE ONLY public.users ALTER COLUMN id SET DEFAULT nextval('public.users_id_seq'::regclass);
ALTER TABLE ONLY public.admin_applications
    ADD CONSTRAINT admin_applications_pkey PRIMARY KEY (id);
ALTER TABLE ONLY public.admin_grants
    ADD CONSTRAINT admin_grants_pkey PRIMARY KEY (id);
ALTER TABLE ONLY public.bans
    ADD CONSTRAINT bans_pkey PRIMARY KEY (id);
ALTER TABLE ONLY public.cat_events
    ADD CONSTRAINT cat_events_pkey PRIMARY KEY (id);
ALTER TABLE ONLY public.cat_prices
    ADD CONSTRAINT cat_prices_pkey PRIMARY KEY (breed);
ALTER TABLE ONLY public.cats
    ADD CONSTRAINT cats_pkey PRIMARY KEY (id);
ALTER TABLE ONLY public.cities
    ADD CONSTRAINT cities_pkey PRIMARY KEY (id);
ALTER TABLE ONLY public.content_votes
    ADD CONSTRAINT content_votes_pkey PRIMARY KEY (user_id, content_id);
ALTER TABLE ONLY public.contents
    ADD CONSTRAINT contents_pkey PRIMARY KEY (id);
ALTER TABLE ONLY public.donations
    ADD CONSTRAINT donations_pkey PRIMARY KEY (id);
ALTER TABLE ONLY public.moderation_actions
    ADD CONSTRAINT moderation_actions_pkey PRIMARY KEY (id);
ALTER TABLE ONLY public.neighborhood_scores
    ADD CONSTRAINT neighborhood_scores_pkey PRIMARY KEY (neighborhood_id);
ALTER TABLE ONLY public.neighborhoods
    ADD CONSTRAINT neighborhoods_pkey PRIMARY KEY (id);
ALTER TABLE ONLY public.notifications
    ADD CONSTRAINT notifications_pkey PRIMARY KEY (id);
ALTER TABLE ONLY public.permissions
    ADD CONSTRAINT permissions_pkey PRIMARY KEY (id);
ALTER TABLE ONLY public.ratings
    ADD CONSTRAINT ratings_pkey PRIMARY KEY (user_id, neighborhood_id);
ALTER TABLE ONLY public.reports
    ADD CONSTRAINT reports_pkey PRIMARY KEY (id);
ALTER TABLE ONLY public.safety_dimensions
    ADD CONSTRAINT safety_dimensions_pkey PRIMARY KEY (id);
ALTER TABLE ONLY public.safety_note_values
    ADD CONSTRAINT safety_note_values_pkey PRIMARY KEY (content_id, dimension_id);
ALTER TABLE ONLY public.safety_options
    ADD CONSTRAINT safety_options_pkey PRIMARY KEY (id);
ALTER TABLE ONLY public.scoring_settings
    ADD CONSTRAINT scoring_settings_pkey PRIMARY KEY (key);
ALTER TABLE ONLY public.sessions
    ADD CONSTRAINT sessions_pkey PRIMARY KEY (id);
ALTER TABLE ONLY public.cities
    ADD CONSTRAINT uni_cities_name UNIQUE (name);
ALTER TABLE ONLY public.cities
    ADD CONSTRAINT uni_cities_slug UNIQUE (slug);
ALTER TABLE ONLY public.permissions
    ADD CONSTRAINT uni_permissions_key UNIQUE (key);
ALTER TABLE ONLY public.safety_dimensions
    ADD CONSTRAINT uni_safety_dimensions_key UNIQUE (key);
ALTER TABLE ONLY public.sessions
    ADD CONSTRAINT uni_sessions_token_hash UNIQUE (token_hash);
ALTER TABLE ONLY public.user_tokens
    ADD CONSTRAINT uni_user_tokens_token_hash UNIQUE (token_hash);
ALTER TABLE ONLY public.users
    ADD CONSTRAINT uni_users_email UNIQUE (email);
ALTER TABLE ONLY public.user_cities
    ADD CONSTRAINT user_cities_pkey PRIMARY KEY (user_id, city_id);
ALTER TABLE ONLY public.user_tokens
    ADD CONSTRAINT user_tokens_pkey PRIMARY KEY (id);
ALTER TABLE ONLY public.users
    ADD CONSTRAINT users_pkey PRIMARY KEY (id);
CREATE INDEX idx_admin_applications_decided_by_id ON public.admin_applications USING btree (decided_by_id);
CREATE UNIQUE INDEX idx_admin_applications_pending_unique ON public.admin_applications USING btree (user_id) WHERE (status = 'pending'::text);
CREATE UNIQUE INDEX idx_admin_grants_active_unique ON public.admin_grants USING btree (admin_id, permission_id, COALESCE(city_id, (0)::bigint)) WHERE (revoked_at IS NULL);
CREATE INDEX idx_admin_grants_city_id ON public.admin_grants USING btree (city_id);
CREATE INDEX idx_admin_grants_granted_by_id ON public.admin_grants USING btree (granted_by_id);
CREATE INDEX idx_bans_issued_by_id ON public.bans USING btree (issued_by_id);
CREATE INDEX idx_cat_events_by_id ON public.cat_events USING btree (by_id);
CREATE INDEX idx_cat_events_cat_id ON public.cat_events USING btree (cat_id);
CREATE INDEX idx_cats_neighborhood_id ON public.cats USING btree (neighborhood_id);
CREATE INDEX idx_cats_owner_id ON public.cats USING btree (owner_id);
CREATE UNIQUE INDEX idx_contents_id_neighborhood_id ON public.contents USING btree (id, neighborhood_id);
CREATE INDEX idx_donations_cat_id ON public.donations USING btree (cat_id);
CREATE INDEX idx_donations_deleted_by_id ON public.donations USING btree (deleted_by_id);
CREATE INDEX idx_donations_user_id ON public.donations USING btree (user_id);
CREATE INDEX idx_moderation_actions_city_id ON public.moderation_actions USING btree (city_id);
CREATE INDEX idx_moderation_actions_content_id ON public.moderation_actions USING btree (content_id);
CREATE INDEX idx_moderation_actions_neighborhood_id ON public.moderation_actions USING btree (neighborhood_id);
CREATE INDEX idx_moderation_actions_target_user_id ON public.moderation_actions USING btree (target_user_id);
CREATE UNIQUE INDEX idx_neighborhoods_city_name ON public.neighborhoods USING btree (city_id, name);
CREATE UNIQUE INDEX idx_neighborhoods_city_slug ON public.neighborhoods USING btree (city_id, slug);
CREATE INDEX idx_notifications_user_created ON public.notifications USING btree (user_id, created_at DESC, id DESC);
CREATE INDEX idx_notifications_user_unread ON public.notifications USING btree (user_id) WHERE (is_read = false);
CREATE INDEX idx_reports_cat_id ON public.reports USING btree (cat_id);
CREATE UNIQUE INDEX idx_reports_open_cat_unique ON public.reports USING btree (reporter_id, cat_id) WHERE (status = 'open'::text);
CREATE UNIQUE INDEX idx_reports_open_unique ON public.reports USING btree (reporter_id, content_id) WHERE (status = 'open'::text);
CREATE UNIQUE INDEX idx_reports_open_user_unique ON public.reports USING btree (reporter_id, target_user_id) WHERE (status = 'open'::text);
CREATE INDEX idx_reports_resolved_by_id ON public.reports USING btree (resolved_by_id);
CREATE INDEX idx_reports_target_user_id ON public.reports USING btree (target_user_id);
CREATE UNIQUE INDEX idx_safety_options_dimension_key ON public.safety_options USING btree (dimension_id, key);
CREATE UNIQUE INDEX idx_safety_options_id_dimension_id ON public.safety_options USING btree (id, dimension_id);
CREATE INDEX idx_users_appointed_by_id ON public.users USING btree (appointed_by_id);
CREATE INDEX idx_users_deleted_at ON public.users USING btree (deleted_at);
CREATE UNIQUE INDEX idx_users_single_owner ON public.users USING btree (is_owner) WHERE is_owner;
ALTER TABLE ONLY public.admin_applications
    ADD CONSTRAINT fk_admin_applications_decided_by FOREIGN KEY (decided_by_id) REFERENCES public.users(id) ON DELETE RESTRICT;
ALTER TABLE ONLY public.admin_applications
    ADD CONSTRAINT fk_admin_applications_user FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE RESTRICT;
ALTER TABLE ONLY public.admin_grants
    ADD CONSTRAINT fk_admin_grants_admin FOREIGN KEY (admin_id) REFERENCES public.users(id) ON DELETE RESTRICT;
ALTER TABLE ONLY public.admin_grants
    ADD CONSTRAINT fk_admin_grants_city FOREIGN KEY (city_id) REFERENCES public.cities(id) ON DELETE RESTRICT;
ALTER TABLE ONLY public.admin_grants
    ADD CONSTRAINT fk_admin_grants_granted_by FOREIGN KEY (granted_by_id) REFERENCES public.users(id) ON DELETE RESTRICT;
ALTER TABLE ONLY public.admin_grants
    ADD CONSTRAINT fk_admin_grants_permission FOREIGN KEY (permission_id) REFERENCES public.permissions(id) ON DELETE RESTRICT;
ALTER TABLE ONLY public.bans
    ADD CONSTRAINT fk_bans_issued_by FOREIGN KEY (issued_by_id) REFERENCES public.users(id) ON DELETE RESTRICT;
ALTER TABLE ONLY public.bans
    ADD CONSTRAINT fk_bans_user FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE RESTRICT;
ALTER TABLE ONLY public.cat_events
    ADD CONSTRAINT fk_cat_events_by FOREIGN KEY (by_id) REFERENCES public.users(id) ON DELETE RESTRICT;
ALTER TABLE ONLY public.cat_events
    ADD CONSTRAINT fk_cat_events_cat FOREIGN KEY (cat_id) REFERENCES public.cats(id) ON DELETE CASCADE;
ALTER TABLE ONLY public.cats
    ADD CONSTRAINT fk_cats_neighborhood FOREIGN KEY (neighborhood_id) REFERENCES public.neighborhoods(id) ON DELETE RESTRICT;
ALTER TABLE ONLY public.cats
    ADD CONSTRAINT fk_cats_owner FOREIGN KEY (owner_id) REFERENCES public.users(id) ON DELETE RESTRICT;
ALTER TABLE ONLY public.content_votes
    ADD CONSTRAINT fk_content_votes_content FOREIGN KEY (content_id) REFERENCES public.contents(id) ON DELETE CASCADE;
ALTER TABLE ONLY public.content_votes
    ADD CONSTRAINT fk_content_votes_user FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE RESTRICT;
ALTER TABLE ONLY public.contents
    ADD CONSTRAINT fk_contents_neighborhood FOREIGN KEY (neighborhood_id) REFERENCES public.neighborhoods(id) ON DELETE RESTRICT;
ALTER TABLE ONLY public.contents
    ADD CONSTRAINT fk_contents_parent FOREIGN KEY (parent_id) REFERENCES public.contents(id) ON DELETE RESTRICT;
ALTER TABLE ONLY public.contents
    ADD CONSTRAINT fk_contents_parent_neighborhood FOREIGN KEY (parent_id, neighborhood_id) REFERENCES public.contents(id, neighborhood_id);
ALTER TABLE ONLY public.contents
    ADD CONSTRAINT fk_contents_root FOREIGN KEY (root_id) REFERENCES public.contents(id) ON DELETE RESTRICT;
ALTER TABLE ONLY public.contents
    ADD CONSTRAINT fk_contents_root_neighborhood FOREIGN KEY (root_id, neighborhood_id) REFERENCES public.contents(id, neighborhood_id);
ALTER TABLE ONLY public.contents
    ADD CONSTRAINT fk_contents_user FOREIGN KEY (author_id) REFERENCES public.users(id) ON DELETE RESTRICT;
ALTER TABLE ONLY public.donations
    ADD CONSTRAINT fk_donations_cat FOREIGN KEY (cat_id) REFERENCES public.cats(id) ON DELETE SET NULL;
ALTER TABLE ONLY public.donations
    ADD CONSTRAINT fk_donations_deleted_by FOREIGN KEY (deleted_by_id) REFERENCES public.users(id) ON DELETE RESTRICT;
ALTER TABLE ONLY public.donations
    ADD CONSTRAINT fk_donations_user FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE RESTRICT;
ALTER TABLE ONLY public.moderation_actions
    ADD CONSTRAINT fk_moderation_actions_actor FOREIGN KEY (actor_id) REFERENCES public.users(id) ON DELETE RESTRICT;
ALTER TABLE ONLY public.moderation_actions
    ADD CONSTRAINT fk_moderation_actions_content FOREIGN KEY (content_id) REFERENCES public.contents(id) ON DELETE RESTRICT;
ALTER TABLE ONLY public.moderation_actions
    ADD CONSTRAINT fk_moderation_actions_target_user FOREIGN KEY (target_user_id) REFERENCES public.users(id) ON DELETE RESTRICT;
ALTER TABLE ONLY public.neighborhood_scores
    ADD CONSTRAINT fk_neighborhood_scores_neighborhood FOREIGN KEY (neighborhood_id) REFERENCES public.neighborhoods(id) ON DELETE CASCADE;
ALTER TABLE ONLY public.neighborhoods
    ADD CONSTRAINT fk_neighborhoods_city FOREIGN KEY (city_id) REFERENCES public.cities(id) ON DELETE RESTRICT;
ALTER TABLE ONLY public.notifications
    ADD CONSTRAINT fk_notifications_actor FOREIGN KEY (actor_id) REFERENCES public.users(id) ON DELETE SET NULL;
ALTER TABLE ONLY public.notifications
    ADD CONSTRAINT fk_notifications_content FOREIGN KEY (content_id) REFERENCES public.contents(id) ON DELETE SET NULL;
ALTER TABLE ONLY public.notifications
    ADD CONSTRAINT fk_notifications_neighborhood FOREIGN KEY (neighborhood_id) REFERENCES public.neighborhoods(id) ON DELETE SET NULL;
ALTER TABLE ONLY public.notifications
    ADD CONSTRAINT fk_notifications_user FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;
ALTER TABLE ONLY public.ratings
    ADD CONSTRAINT fk_ratings_neighborhood FOREIGN KEY (neighborhood_id) REFERENCES public.neighborhoods(id) ON DELETE RESTRICT;
ALTER TABLE ONLY public.ratings
    ADD CONSTRAINT fk_ratings_user FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE RESTRICT;
ALTER TABLE ONLY public.reports
    ADD CONSTRAINT fk_reports_cat FOREIGN KEY (cat_id) REFERENCES public.cats(id) ON DELETE CASCADE;
ALTER TABLE ONLY public.reports
    ADD CONSTRAINT fk_reports_content FOREIGN KEY (content_id) REFERENCES public.contents(id) ON DELETE CASCADE;
ALTER TABLE ONLY public.reports
    ADD CONSTRAINT fk_reports_reporter FOREIGN KEY (reporter_id) REFERENCES public.users(id) ON DELETE RESTRICT;
ALTER TABLE ONLY public.reports
    ADD CONSTRAINT fk_reports_resolved_by FOREIGN KEY (resolved_by_id) REFERENCES public.users(id) ON DELETE RESTRICT;
ALTER TABLE ONLY public.reports
    ADD CONSTRAINT fk_reports_target_user FOREIGN KEY (target_user_id) REFERENCES public.users(id) ON DELETE RESTRICT;
ALTER TABLE ONLY public.safety_note_values
    ADD CONSTRAINT fk_safety_note_values_content FOREIGN KEY (content_id) REFERENCES public.contents(id) ON DELETE CASCADE;
ALTER TABLE ONLY public.safety_note_values
    ADD CONSTRAINT fk_safety_note_values_dimension FOREIGN KEY (dimension_id) REFERENCES public.safety_dimensions(id) ON DELETE RESTRICT;
ALTER TABLE ONLY public.safety_note_values
    ADD CONSTRAINT fk_safety_note_values_option FOREIGN KEY (option_id) REFERENCES public.safety_options(id) ON DELETE RESTRICT;
ALTER TABLE ONLY public.safety_note_values
    ADD CONSTRAINT fk_safety_note_values_option_dimension FOREIGN KEY (option_id, dimension_id) REFERENCES public.safety_options(id, dimension_id);
ALTER TABLE ONLY public.safety_options
    ADD CONSTRAINT fk_safety_options_dimension FOREIGN KEY (dimension_id) REFERENCES public.safety_dimensions(id) ON DELETE RESTRICT;
ALTER TABLE ONLY public.sessions
    ADD CONSTRAINT fk_sessions_user FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;
ALTER TABLE ONLY public.user_cities
    ADD CONSTRAINT fk_user_cities_city FOREIGN KEY (city_id) REFERENCES public.cities(id) ON DELETE CASCADE;
ALTER TABLE ONLY public.user_cities
    ADD CONSTRAINT fk_user_cities_user FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;
ALTER TABLE ONLY public.user_tokens
    ADD CONSTRAINT fk_user_tokens_user FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;
ALTER TABLE ONLY public.users
    ADD CONSTRAINT fk_users_appointed_by FOREIGN KEY (appointed_by_id) REFERENCES public.users(id) ON DELETE RESTRICT;
