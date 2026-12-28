export type User = {
    id: number;
    name: string;
    email: string;
    is_admin: boolean;
    suspended_at: string | null;
    created_at: string;
    updated_at: string;
};

export type Game = {
    id: number;
    slug: string;
    name: string;
    status: 'active' | 'archived';
    archived_at: string | null;
    created_at: string;
    updated_at: string;
    instances?: GameInstance[];
};

export type GameInstance = {
    id: number;
    game_id: number;
    slug: string;
    name: string;
    status: 'active' | 'archived';
    accept_late_orders: boolean;
    quota_bytes: number | null;
    archived_at: string | null;
    created_at: string;
    updated_at: string;
    game?: Game | null;
};

export type Membership = {
    id: number;
    game_id: number;
    game_instance_id: number | null;
    user_id: number;
    role: 'gamemaster' | 'player';
    status: 'active' | 'retired';
    retired_at: string | null;
    created_at: string;
    updated_at: string;
    game?: Game | null;
    game_instance?: GameInstance | null;
    user?: User | null;
};

export type Position = {
    id: number;
    game_instance_id: number;
    identifier: string;
    display_name: string | null;
    status: 'active' | 'retired';
    retired_at: string | null;
    created_at: string;
    updated_at: string;
};

export type Turn = {
    id: number;
    game_instance_id: number;
    sequence: number;
    label: string;
    state: 'draft' | 'open' | 'locked' | 'published' | 'archived';
    deadline_at: string | null;
    opened_at: string | null;
    locked_at: string | null;
    published_at: string | null;
    archived_at: string | null;
    created_at: string;
    updated_at: string;
};

export type GameFile = {
    id: number;
    game_instance_id: number;
    turn_id: number | null;
    position_id: number | null;
    category: 'order' | 'private_report' | 'shared_report' | 'resource' | 'gm_working';
    uploaded_by: number;
    original_name: string;
    content_type: string;
    size_bytes: number;
    sha256: string;
    version: number;
    replaces_file_id: number | null;
    published_at: string | null;
    present_at_lock: boolean;
    hidden_at: string | null;
    deleted_at: string | null;
    purged_at: string | null;
    created_at: string;
    updated_at: string;
    position?: Position | null;
};

export type AuditEvent = {
    id: number;
    occurred_at: string;
    actor_user_id: number | null;
    game_id: number | null;
    action: string;
    subject_type: string | null;
    subject_id: number | null;
    detail: string | null;
};

export type InvitationRow = {
    id: number;
    email: string;
    scope: string;
    status: 'Pending' | 'Accepted' | 'Expired' | 'Revoked';
    pending: boolean;
    expires_at: string;
    created_at: string;
};

export type SharedProps = {
    name: string;
    status?: string | null;
    auth: {
        user: User | null;
        impersonator: User | null;
        can: {
            admin: boolean;
        };
    };
    flash?: {
        status?: string;
        plain_text_token?: string;
        accept_url?: string;
    };
};

export type SessionItem = {
    id: string;
    ip_address: string | null;
    user_agent: string | null;
    last_activity: string;
    current: boolean;
};

export type PersonalAccessToken = {
    id: number;
    name: string;
    scopes: string[];
    last_used_at: string | null;
    expires_at: string | null;
    created_at: string;
};
