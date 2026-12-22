export type Community = 'artlab' | 'bms'

export interface Roles {
  kiln_master: boolean
  admin: boolean
}

export interface Me {
  id: number
  display_name: string
  avatar_url: string | null
  community: Community
  roles: Roles
}

export interface AuthProviders {
  discord: boolean
  slack: boolean
  dev: boolean
}

// ── Firings (mirrors internal/api/firings.go) ───────────────────────────────

export type FiringStatus =
  | 'proposed'
  | 'scheduled'
  | 'on_hold'
  | 'firing'
  | 'cooling'
  | 'completed'
  | 'cancelled'
  /** A kiln master (or the end-of-day expiry) turned the proposal down. Terminal. */
  | 'declined'

export type RequestStatus = 'pending' | 'approved' | 'declined' | 'withdrawn'

export interface UserRef {
  id: number
  name: string
}

export interface Fullness {
  calculated_pct: number
  display_pct: number
  overridden: boolean
  room_left_pct: number
}

export interface Firing {
  id: number
  kiln_id: number
  title: string
  firing_type: string
  cone: string
  notes: string
  /** YYYY-MM-DD: the day it's booked for. No start time is promised. */
  scheduled_date: string
  status: FiringStatus
  hold_reason: string | null
  cancel_reason: string | null
  /** Why the proposal was declined. Only the proposer and kiln masters see a declined firing. */
  decline_reason: string | null
  /** Set when a kiln master accepted it: false if it was already full, so it was never announced. */
  announce: boolean
  proposer: UserRef
  /** The kiln master who took this firing, or null while it needs one. */
  managed_by: UserRef | null
  proposer_description: string
  proposer_share_pct: number
  proposer_cone: string
  proposer_clay_body: string | null
  fullness: Fullness
  requests_close_at: string
  requests_closed_manually: boolean
  requests_open: boolean
  profile_id: number | null
  firing_minutes: number
  cooldown_minutes: number
  started_at: string | null
  firing_ends_at: string | null
  unloadable_at: string | null
  cooling_at: string | null
  unloaded_at: string | null
  ready_to_unload: boolean
  /** Set when the system completed it because nobody marked it unloaded (D67). */
  auto_completed_at: string | null
  created_at: string
}

export type TimestampField = 'started_at' | 'cooling_at' | 'unloaded_at'

export interface Participant {
  id: number
  name: string
  share_pct: number
}

export interface FiringSummary extends Firing {
  approved_count: number
  pending_count: number
  is_mine: boolean
  /** Everyone with work in the firing, biggest share first. */
  participants: Participant[]
}

export interface FiringRequest {
  id: number
  user: UserRef
  user_avatar_url: string | null
  user_community: Community
  description: string
  estimated_share_pct: number
  cone: string
  clay_body: string | null
  glazed: boolean
  status: RequestStatus
  decision_note?: string | null
  decided_at: string | null
  compatibility_warning?: string | null
  created_at: string
  can: { edit: boolean; withdraw: boolean; decide: boolean }
}

export interface FiringEvent {
  id: number
  type: string
  actor: UserRef | null
  from_status: FiringStatus | null
  to_status: FiringStatus | null
  occurred_at: string
  note: string | null
  source: 'web' | 'kiln_qr' | 'system'
}

export interface FiringPerms {
  request: boolean
  manage: boolean
  claim: boolean
  unclaim: boolean
  change_profile: boolean
  hold: boolean
  release: boolean
  reschedule: boolean
  cancel: boolean
  /** Kiln masters can decline a proposal with a reason. */
  decline: boolean
  /** Work someone in, already approved (kiln masters, accepted until unloaded). */
  add_people: boolean
  next_steps: FiringStatus[]
  blocked_reason: string
  backdate: boolean
  correct_timestamps: boolean
}

export interface FiringDetail {
  firing: Firing
  requests: FiringRequest[]
  my_request: FiringRequest | null
  events: FiringEvent[]
  can: FiringPerms
}

export interface MutationResult extends FiringDetail {
  warnings: string[]
}

export interface Kiln {
  id: number
  name: string
  active: boolean
  interior_width_in: number | null
  interior_depth_in: number | null
  interior_height_in: number | null
  shelf_count: number | null
  share_per_shelf_pct: number | null
}

export interface Profile {
  id: number
  kiln_id: number
  name: string
  firing_type: string
  cone: string
  firing_minutes: number
  cooldown_minutes: number
  active: boolean
}

export interface ProfileValues {
  name: string
  firing_type: string
  cone: string
  firing_minutes: number
  cooldown_minutes: number
}

export interface ProfileInput extends ProfileValues {
  kiln_id: number
  active: boolean
}

export interface Blackout {
  id: number
  kiln_id: number
  /** YYYY-MM-DD, inclusive. */
  start_date: string
  /** YYYY-MM-DD, inclusive. */
  end_date: string
  reason: string
}

export interface BlackoutInput {
  kiln_id: number
  start_date: string
  end_date: string
  reason: string
}

export interface Options {
  timezone: string
  min_notice_hours: number
  request_cutoff_hours: number
  firing_types: string[]
  cones: string[]
  /** Active kilns first; inactive ones are kept so old firings still show their kiln. */
  kilns: Kiln[]
  /** Active firing profiles, filtered by kiln in the proposal form. */
  profiles: Profile[]
  /** Dates each kiln can't take new firings. */
  blackouts: Blackout[]
  /** Days live firings hold on each kiln (their day and the next, to cool). */
  booked: BookedDays[]
  /** On-hold firings a new proposal would join, oldest first (D65). Ones you're already in are left out. */
  waiting: WaitingFiring[]
}

/** An on-hold firing waiting for more work (D65). No id, title or names. */
export interface WaitingFiring {
  kiln_id: number
  firing_type: string
  cone: string
  /** YYYY-MM-DD: its current (old) day. */
  scheduled_date: string
}

/** What proposing returns: the new firing, or the waiting one it joined. */
export interface CreatedFiring extends FiringDetail {
  joined: boolean
}

/** A live firing's kiln days (D64). No id or title: proposals are private. */
export interface BookedDays {
  kiln_id: number
  /** YYYY-MM-DD: the firing day. */
  start_date: string
  /** YYYY-MM-DD, inclusive: the cooling / unload day. */
  end_date: string
}

export interface KilnFiring {
  id: number
  kiln_id: number
  title: string
  firing_type: string
  cone: string
  /** YYYY-MM-DD: the day it's booked for. No start time is promised. */
  scheduled_date: string
  status: FiringStatus
  proposer_name: string
  owner_name: string
}

export interface KilnView {
  kiln: Kiln | null
  firings: KilnFiring[]
}

export interface AdvanceInput {
  to: FiringStatus
  occurred_at?: string | null
  note?: string | null
  source: 'web' | 'kiln_qr'
}

export interface AdminUser {
  id: number
  display_name: string
  avatar_url: string | null
  community: Community
  provider: 'discord' | 'slack'
  is_kiln_master: boolean
  is_admin: boolean
  last_login_at: string
}

export interface NewFiring {
  kiln_id: number
  /** Exactly one of profile_id/custom is set. */
  profile_id: number | null
  custom: ProfileValues | null
  notes: string
  /** YYYY-MM-DD: the day it's booked for. No start time is promised. */
  scheduled_date: string
  description: string
  share_pct: number
  proposer_cone: string
  clay_body: string | null
  /** Custom values only; kiln masters/admins. */
  save_profile: boolean
}

export interface RequestInput {
  description: string
  share_pct: number
  cone: string
  clay_body: string | null
  glazed: boolean
}

export interface OutboxItem {
  id: number
  kind: 'channel_upsert' | 'dm'
  platform: 'discord' | 'slack'
  status: 'pending' | 'sent' | 'failed'
  attempts: number
  last_error: string | null
  next_attempt_at: string
  created_at: string
  payload: {
    firing_id?: number
    user_id?: number
    thread?: string
    text?: string
    /** Set on admin resends: the row this is a copy of. */
    resend_of?: number
    /** Admin resend of a card as a brand-new card. */
    repost?: boolean
  }
  /** What the worker did: where it went, or why nothing was sent. Null until sent (and for older rows). */
  detail: string | null
  firing_title: string | null
  /** DMs: who it was for. */
  recipient_name: string | null
  /** Channel cards: where the firing's card lives once posted. */
  card_channel_id: string | null
  card_thread_id: string | null
}

export interface NotificationLog {
  dry_run: boolean
  discord: boolean
  slack: boolean
  /** Where new channel cards go right now ('' when not set). */
  channels: { discord: string; slack: string }
  items: OutboxItem[]
}

/** Activity feed filter (?category=). Firing rows are always 'firing'; automatic ones have source 'system'. */
export type ActivityCategory = 'firing' | 'auth' | 'admin' | 'system'

/** One row of the admin activity feed: a firing event or an audit_log entry. */
export interface ActivityItem {
  /** Which table it came from. */
  kind: 'firing' | 'audit'
  id: number
  /** When it was recorded. */
  at: string
  category: ActivityCategory
  /** Null: automatic, or nobody was signed in (a refused sign-in). */
  actor: { id: number; name: string } | null
  /** audit: e.g. 'settings.updated'; firing: the event type, e.g. 'status_change'. */
  action: string
  source: 'web' | 'kiln_qr' | 'system'
  // audit rows
  summary?: string
  target_type?: string
  target_id?: number
  details?: { changes?: { field: string; from: unknown; to: unknown }[] } & Record<string, unknown>
  client_ip?: string
  // firing rows
  firing_id?: number
  firing_title?: string
  from_status?: FiringStatus
  to_status?: FiringStatus
  note?: string
  /** When it actually happened, if that differs from `at` (back-dated by a kiln master, or caught up by a job). */
  occurred_at?: string
}

export interface ActivityPage {
  items: ActivityItem[]
  /** Cursor for the next (older) page, or null at the end. */
  next: string | null
}

/** Someone who has signed in, for the kiln master's "Add someone" picker. */
export interface Person {
  id: number
  name: string
  avatar_url: string | null
  community: 'artlab' | 'bms'
}

export interface AddParticipantInput {
  user_id: number
  share_pct: number
  /** Blank → "Added by <you>". */
  description: string
}

// ── Public page (§9A) ───────────────────────────────────────────────────────

export interface PublicFiring {
  id: number
  kiln_name?: string
  title: string
  firing_type: string
  cone: string
  /** YYYY-MM-DD: the day it's booked for. No start time is promised. */
  scheduled_date: string
  status: FiringStatus
  fullness_pct: number
  room_left_pct: number
  requests_close_at: string
  requests_open: boolean
  /** Full when a kiln master accepted it, so it's booked but takes no requests. */
  full: boolean
  participant_count: number
  started_at: string | null
  unloadable_at: string | null
}

export interface PublicBlackout {
  id: number
  kiln_name?: string
  /** YYYY-MM-DD, inclusive. */
  start_date: string
  /** YYYY-MM-DD, inclusive. */
  end_date: string
  reason?: string
}

export interface Upcoming {
  timezone: string
  days_ahead: number
  firings: PublicFiring[]
  /** Kiln date ranges that can't take new firings. */
  blackouts: PublicBlackout[]
}

// ── Admin settings ──────────────────────────────────────────────────────────

export interface Settings {
  timezone: string
  min_notice_hours: number
  request_cutoff_hours: number
  underfilled_threshold_pct: number
  firing_types: string[]
  cones: string[]
  discord_channel_id: string
  slack_channel_id: string
  missed_start_grace_minutes: number
  missed_unload_grace_minutes: number
  escalation_grace_minutes: number
  day_reminder_hour: number
  public_page_days_ahead: number
  auto_complete_hours: number
}

export interface AdminSettings {
  settings: Settings
  kilns: Kiln[]
  profiles: Profile[]
  env: {
    base_url: string
    discord_bot: boolean
    slack_bot: boolean
    discord_channel_fallback: string
    slack_channel_fallback: string
    dry_run: boolean
  }
}

export type KilnInput = Omit<Kiln, 'id'>

// ── Public rules (GET /api/public/rules) ────────────────────────────────────

/** Studio rules anyone can read; fills {placeholders} in help copy. No names or private data. */
export interface PublicRules {
  timezone: string
  min_notice_hours: number
  request_cutoff_hours: number
  underfilled_threshold_pct: number
  missed_start_grace_minutes: number
  missed_unload_grace_minutes: number
  escalation_grace_minutes: number
  day_reminder_hour: number
  public_page_days_ahead: number
  auto_complete_hours: number
}
