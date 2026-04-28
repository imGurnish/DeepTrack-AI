// ─── Mock Data for DeepTrack-AI Dashboard ────────────────────────────────────
// All data is static so the frontend works without the backend.

export interface Candidate {
  id: string;
  platform: 'google' | 'telegram' | 'instagram';
  source_url: string;
  media_url: string;
  title: string;
  description: string;
  account: string;
  keywords: string[];
  status: 'new' | 'processing' | 'matched' | 'dismissed';
  crawled_at: string;
  created_at: string;
}

export interface Evidence {
  id: string;
  match_timestamp: string;
  frame_url: string;
  source_media_url: string;
  similarity_score: number;
  tampering_score: number | null;
  confidence_level: 'HIGH' | 'MEDIUM' | 'LOW';
  status: 'NEW' | 'NEEDS_REVIEW' | 'CONFIRMED' | 'REJECTED' | 'ACTIONED';
  sports_match_title: string;
  suspect_site: string;
  candidate_id: string;
  created_at: string;
}

export interface SuspectSite {
  id: string;
  domain: string;
  site_type: string;
  flagginess_score: number;
  total_match_count: number;
  is_blocked: boolean;
  first_detected_at: string;
  last_detected_at: string;
}

export interface DailyActivity {
  day: string;
  candidates: number;
  matches: number;
}

export interface Organisation {
  id: string;
  name: string;
  contact_email: string;
  region: string;
  is_active: boolean;
  crawlers: CrawlerConfig[];
}

export interface CrawlerConfig {
  platform: string;
  enabled: boolean;
  last_run: string;
  schedule: string;
  results_last_run: number;
}

// ─── Candidates ──────────────────────────────────────────────────────────────

export const mockCandidates: Candidate[] = [
  {
    id: 'cand_001',
    platform: 'google',
    source_url: 'https://fishystreams.tv/live/premier-league-2025',
    media_url: 'https://fishystreams.tv/cdn/stream_001.m3u8',
    title: 'Premier League Live Stream – Free HD',
    description: 'Watch Premier League live for free. No sign-up required. HD quality streaming.',
    account: 'fishystreams.tv',
    keywords: ['premier league', 'live stream', 'free football'],
    status: 'matched',
    crawled_at: '2025-04-28T14:22:00Z',
    created_at: '2025-04-28T14:22:05Z',
  },
  {
    id: 'cand_002',
    platform: 'telegram',
    source_url: 'https://t.me/sports_piracy_hub/4521',
    media_url: 'https://t.me/sports_piracy_hub/4521/media',
    title: 'UCL Final Full Match Replay',
    description: 'Champions League Final full match download link inside.',
    account: '@sports_piracy_hub',
    keywords: ['UCL', 'champions league', 'full match', 'download'],
    status: 'matched',
    crawled_at: '2025-04-28T12:10:00Z',
    created_at: '2025-04-28T12:10:03Z',
  },
  {
    id: 'cand_003',
    platform: 'instagram',
    source_url: 'https://instagram.com/p/Cx7Yz123abc',
    media_url: 'https://instagram.com/p/Cx7Yz123abc/media',
    title: 'Goal highlight compilation',
    description: 'Best goals of the week ⚽🔥 #premierleague #goals',
    account: '@goal_highlights_hd',
    keywords: ['premier league', 'goals', 'highlights'],
    status: 'processing',
    crawled_at: '2025-04-28T10:45:00Z',
    created_at: '2025-04-28T10:45:02Z',
  },
  {
    id: 'cand_004',
    platform: 'google',
    source_url: 'https://sportsstream24.com/la-liga/real-madrid-vs-barcelona',
    media_url: 'https://sportsstream24.com/cdn/clasico_live.m3u8',
    title: 'El Clasico Live – Real Madrid vs Barcelona',
    description: 'Free live stream of El Clasico. Multiple language commentary available.',
    account: 'sportsstream24.com',
    keywords: ['la liga', 'el clasico', 'real madrid', 'barcelona'],
    status: 'new',
    crawled_at: '2025-04-28T09:30:00Z',
    created_at: '2025-04-28T09:30:04Z',
  },
  {
    id: 'cand_005',
    platform: 'telegram',
    source_url: 'https://t.me/nba_replays/891',
    media_url: 'https://t.me/nba_replays/891/video',
    title: 'NBA Playoffs Game 5 – Full Replay',
    description: 'Lakers vs Nuggets Game 5 full replay. 4K quality.',
    account: '@nba_replays',
    keywords: ['NBA', 'playoffs', 'lakers', 'nuggets', 'replay'],
    status: 'new',
    crawled_at: '2025-04-28T08:15:00Z',
    created_at: '2025-04-28T08:15:01Z',
  },
  {
    id: 'cand_006',
    platform: 'instagram',
    source_url: 'https://instagram.com/reel/Dy9Kp456def',
    media_url: 'https://instagram.com/reel/Dy9Kp456def/media',
    title: 'F1 Monaco GP Crash Compilation',
    description: 'Most dramatic moments from Monaco GP 🏎️💥',
    account: '@f1_clips_unofficial',
    keywords: ['F1', 'monaco', 'grand prix', 'crash'],
    status: 'dismissed',
    crawled_at: '2025-04-27T22:00:00Z',
    created_at: '2025-04-27T22:00:02Z',
  },
  {
    id: 'cand_007',
    platform: 'google',
    source_url: 'https://livefootball.cc/epl/arsenal-vs-chelsea',
    media_url: 'https://livefootball.cc/cdn/epl_arsenal_chelsea.m3u8',
    title: 'Arsenal vs Chelsea – Live Free Stream',
    description: 'Watch Arsenal vs Chelsea live. No registration needed.',
    account: 'livefootball.cc',
    keywords: ['EPL', 'arsenal', 'chelsea', 'free stream'],
    status: 'matched',
    crawled_at: '2025-04-27T19:30:00Z',
    created_at: '2025-04-27T19:30:03Z',
  },
  {
    id: 'cand_008',
    platform: 'telegram',
    source_url: 'https://t.me/cricket_streams/2103',
    media_url: 'https://t.me/cricket_streams/2103/video',
    title: 'IPL 2025 Final – Live Feed',
    description: 'IPL Final streaming link. Join channel for updates.',
    account: '@cricket_streams',
    keywords: ['IPL', 'cricket', 'final', 'live'],
    status: 'processing',
    crawled_at: '2025-04-27T16:45:00Z',
    created_at: '2025-04-27T16:45:01Z',
  },
  {
    id: 'cand_009',
    platform: 'google',
    source_url: 'https://streamsport.io/tennis/wimbledon-final',
    media_url: 'https://streamsport.io/cdn/wimbledon_final.m3u8',
    title: 'Wimbledon Final 2025 Free Stream',
    description: 'Watch Wimbledon final live for free in HD quality.',
    account: 'streamsport.io',
    keywords: ['wimbledon', 'tennis', 'final', 'live stream'],
    status: 'new',
    crawled_at: '2025-04-27T14:20:00Z',
    created_at: '2025-04-27T14:20:05Z',
  },
  {
    id: 'cand_010',
    platform: 'instagram',
    source_url: 'https://instagram.com/p/Ez3Mn789ghi',
    media_url: 'https://instagram.com/p/Ez3Mn789ghi/media',
    title: 'UFC 312 Full Fight – Main Event',
    description: 'Main event full fight reupload 🥊',
    account: '@ufc_replays_hq',
    keywords: ['UFC', 'fight', 'main event', 'replay'],
    status: 'matched',
    crawled_at: '2025-04-27T11:00:00Z',
    created_at: '2025-04-27T11:00:02Z',
  },
  {
    id: 'cand_011',
    platform: 'telegram',
    source_url: 'https://t.me/football_clips_hd/5601',
    media_url: 'https://t.me/football_clips_hd/5601/video',
    title: 'Messi Hat-trick – All 3 Goals HD',
    description: 'Lionel Messi incredible hat-trick with all angles.',
    account: '@football_clips_hd',
    keywords: ['messi', 'hat-trick', 'goals', 'highlights'],
    status: 'new',
    crawled_at: '2025-04-27T08:30:00Z',
    created_at: '2025-04-27T08:30:01Z',
  },
  {
    id: 'cand_012',
    platform: 'google',
    source_url: 'https://freeboxing.live/canelo-vs-benavidez',
    media_url: 'https://freeboxing.live/cdn/canelo_stream.m3u8',
    title: 'Canelo vs Benavidez Live PPV Stream',
    description: 'Free PPV stream for Canelo vs Benavidez fight night.',
    account: 'freeboxing.live',
    keywords: ['boxing', 'canelo', 'benavidez', 'PPV', 'free stream'],
    status: 'processing',
    crawled_at: '2025-04-26T23:00:00Z',
    created_at: '2025-04-26T23:00:04Z',
  },
];

// ─── Evidence ────────────────────────────────────────────────────────────────

export const mockEvidence: Evidence[] = [
  {
    id: 'ev_001',
    match_timestamp: '2025-04-28T14:25:00Z',
    frame_url: '/evidence/frame_001.jpg',
    source_media_url: 'https://fishystreams.tv/live/premier-league-2025',
    similarity_score: 96.4,
    tampering_score: 12.3,
    confidence_level: 'HIGH',
    status: 'CONFIRMED',
    sports_match_title: 'Premier League – Man City vs Liverpool',
    suspect_site: 'fishystreams.tv',
    candidate_id: 'cand_001',
    created_at: '2025-04-28T14:25:02Z',
  },
  {
    id: 'ev_002',
    match_timestamp: '2025-04-28T12:15:00Z',
    frame_url: '/evidence/frame_002.jpg',
    source_media_url: 'https://t.me/sports_piracy_hub/4521',
    similarity_score: 91.7,
    tampering_score: 28.5,
    confidence_level: 'HIGH',
    status: 'NEEDS_REVIEW',
    sports_match_title: 'UCL Final – Real Madrid vs Bayern Munich',
    suspect_site: 't.me/sports_piracy_hub',
    candidate_id: 'cand_002',
    created_at: '2025-04-28T12:15:03Z',
  },
  {
    id: 'ev_003',
    match_timestamp: '2025-04-27T19:35:00Z',
    frame_url: '/evidence/frame_003.jpg',
    source_media_url: 'https://livefootball.cc/epl/arsenal-vs-chelsea',
    similarity_score: 88.2,
    tampering_score: 35.1,
    confidence_level: 'MEDIUM',
    status: 'CONFIRMED',
    sports_match_title: 'EPL – Arsenal vs Chelsea',
    suspect_site: 'livefootball.cc',
    candidate_id: 'cand_007',
    created_at: '2025-04-27T19:35:04Z',
  },
  {
    id: 'ev_004',
    match_timestamp: '2025-04-27T11:05:00Z',
    frame_url: '/evidence/frame_004.jpg',
    source_media_url: 'https://instagram.com/p/Ez3Mn789ghi',
    similarity_score: 94.1,
    tampering_score: 18.9,
    confidence_level: 'HIGH',
    status: 'ACTIONED',
    sports_match_title: 'UFC 312 Main Event',
    suspect_site: 'instagram.com',
    candidate_id: 'cand_010',
    created_at: '2025-04-27T11:05:01Z',
  },
  {
    id: 'ev_005',
    match_timestamp: '2025-04-27T09:00:00Z',
    frame_url: '/evidence/frame_005.jpg',
    source_media_url: 'https://streamsport.io/tennis/wimbledon-final',
    similarity_score: 72.6,
    tampering_score: 45.3,
    confidence_level: 'MEDIUM',
    status: 'NEW',
    sports_match_title: 'Wimbledon Final 2025',
    suspect_site: 'streamsport.io',
    candidate_id: 'cand_009',
    created_at: '2025-04-27T09:00:03Z',
  },
  {
    id: 'ev_006',
    match_timestamp: '2025-04-26T23:10:00Z',
    frame_url: '/evidence/frame_006.jpg',
    source_media_url: 'https://freeboxing.live/canelo-vs-benavidez',
    similarity_score: 67.8,
    tampering_score: 52.1,
    confidence_level: 'LOW',
    status: 'NEEDS_REVIEW',
    sports_match_title: 'Canelo vs Benavidez PPV',
    suspect_site: 'freeboxing.live',
    candidate_id: 'cand_012',
    created_at: '2025-04-26T23:10:05Z',
  },
  {
    id: 'ev_007',
    match_timestamp: '2025-04-26T20:30:00Z',
    frame_url: '/evidence/frame_007.jpg',
    source_media_url: 'https://t.me/nba_replays/891',
    similarity_score: 85.3,
    tampering_score: 22.7,
    confidence_level: 'MEDIUM',
    status: 'NEW',
    sports_match_title: 'NBA Playoffs – Lakers vs Nuggets G5',
    suspect_site: 't.me/nba_replays',
    candidate_id: 'cand_005',
    created_at: '2025-04-26T20:30:02Z',
  },
  {
    id: 'ev_008',
    match_timestamp: '2025-04-26T18:15:00Z',
    frame_url: '/evidence/frame_008.jpg',
    source_media_url: 'https://t.me/cricket_streams/2103',
    similarity_score: 93.9,
    tampering_score: null,
    confidence_level: 'HIGH',
    status: 'CONFIRMED',
    sports_match_title: 'IPL 2025 Final',
    suspect_site: 't.me/cricket_streams',
    candidate_id: 'cand_008',
    created_at: '2025-04-26T18:15:04Z',
  },
];

// ─── Suspect Sites ───────────────────────────────────────────────────────────

export const mockSuspectSites: SuspectSite[] = [
  {
    id: 'ss_001',
    domain: 'fishystreams.tv',
    site_type: 'UNAUTHORIZED_STREAM',
    flagginess_score: 94.2,
    total_match_count: 47,
    is_blocked: true,
    first_detected_at: '2024-11-15T10:00:00Z',
    last_detected_at: '2025-04-28T14:22:00Z',
  },
  {
    id: 'ss_002',
    domain: 't.me/sports_piracy_hub',
    site_type: 'SOCIAL_MEDIA',
    flagginess_score: 87.6,
    total_match_count: 31,
    is_blocked: false,
    first_detected_at: '2024-12-01T08:00:00Z',
    last_detected_at: '2025-04-28T12:10:00Z',
  },
  {
    id: 'ss_003',
    domain: 'livefootball.cc',
    site_type: 'UNAUTHORIZED_STREAM',
    flagginess_score: 82.1,
    total_match_count: 23,
    is_blocked: true,
    first_detected_at: '2025-01-10T14:00:00Z',
    last_detected_at: '2025-04-27T19:30:00Z',
  },
  {
    id: 'ss_004',
    domain: 'sportsstream24.com',
    site_type: 'UNAUTHORIZED_STREAM',
    flagginess_score: 76.5,
    total_match_count: 18,
    is_blocked: false,
    first_detected_at: '2025-02-05T11:00:00Z',
    last_detected_at: '2025-04-28T09:30:00Z',
  },
  {
    id: 'ss_005',
    domain: 'freeboxing.live',
    site_type: 'UNAUTHORIZED_STREAM',
    flagginess_score: 68.3,
    total_match_count: 9,
    is_blocked: false,
    first_detected_at: '2025-03-12T20:00:00Z',
    last_detected_at: '2025-04-26T23:00:00Z',
  },
];

// ─── Dashboard Stats ─────────────────────────────────────────────────────────

export const dashboardStats = {
  totalCandidates: 1248,
  confirmedMatches: 342,
  activeCrawlers: 3,
  threatScore: 78.5,
  newToday: 24,
  processingCount: 89,
  matchRate: 27.4,
  avgSimilarity: 84.2,
};

// ─── Activity Chart Data (last 7 days) ──────────────────────────────────────

export const activityData: DailyActivity[] = [
  { day: 'Mon', candidates: 42, matches: 12 },
  { day: 'Tue', candidates: 38, matches: 9 },
  { day: 'Wed', candidates: 55, matches: 18 },
  { day: 'Thu', candidates: 47, matches: 14 },
  { day: 'Fri', candidates: 63, matches: 22 },
  { day: 'Sat', candidates: 71, matches: 28 },
  { day: 'Sun', candidates: 58, matches: 19 },
];

// ─── Organisation ────────────────────────────────────────────────────────────

export const mockOrganisation: Organisation = {
  id: 'org_001',
  name: 'Global Sports Media Corp',
  contact_email: 'protection@gsmc.com',
  region: 'Europe',
  is_active: true,
  crawlers: [
    {
      platform: 'Google Search',
      enabled: true,
      last_run: '2025-04-28T14:00:00Z',
      schedule: 'Every 30 minutes',
      results_last_run: 18,
    },
    {
      platform: 'Telegram',
      enabled: true,
      last_run: '2025-04-28T13:45:00Z',
      schedule: 'Every 15 minutes',
      results_last_run: 7,
    },
    {
      platform: 'Instagram',
      enabled: true,
      last_run: '2025-04-28T13:30:00Z',
      schedule: 'Every 1 hour',
      results_last_run: 4,
    },
  ],
};

// ─── Platform helpers ────────────────────────────────────────────────────────

export const platformColors: Record<string, { bg: string; text: string; border: string }> = {
  google: { bg: 'bg-blue-500/10', text: 'text-blue-400', border: 'border-blue-500/20' },
  telegram: { bg: 'bg-sky-500/10', text: 'text-sky-400', border: 'border-sky-500/20' },
  instagram: { bg: 'bg-pink-500/10', text: 'text-pink-400', border: 'border-pink-500/20' },
};

export const statusColors: Record<string, { bg: string; text: string; border: string; dot: string }> = {
  new: { bg: 'bg-emerald-500/10', text: 'text-emerald-400', border: 'border-emerald-500/20', dot: 'bg-emerald-400' },
  processing: { bg: 'bg-amber-500/10', text: 'text-amber-400', border: 'border-amber-500/20', dot: 'bg-amber-400' },
  matched: { bg: 'bg-red-500/10', text: 'text-red-400', border: 'border-red-500/20', dot: 'bg-red-400' },
  dismissed: { bg: 'bg-gray-500/10', text: 'text-gray-400', border: 'border-gray-500/20', dot: 'bg-gray-500' },
};

export const evidenceStatusColors: Record<string, { bg: string; text: string; border: string }> = {
  NEW: { bg: 'bg-emerald-500/10', text: 'text-emerald-400', border: 'border-emerald-500/20' },
  NEEDS_REVIEW: { bg: 'bg-amber-500/10', text: 'text-amber-400', border: 'border-amber-500/20' },
  CONFIRMED: { bg: 'bg-red-500/10', text: 'text-red-400', border: 'border-red-500/20' },
  REJECTED: { bg: 'bg-gray-500/10', text: 'text-gray-400', border: 'border-gray-500/20' },
  ACTIONED: { bg: 'bg-indigo-500/10', text: 'text-indigo-400', border: 'border-indigo-500/20' },
};

// ─── Utility ─────────────────────────────────────────────────────────────────

export function formatDate(iso: string): string {
  return new Date(iso).toLocaleDateString('en-US', {
    month: 'short',
    day: 'numeric',
    year: 'numeric',
  });
}

export function formatDateTime(iso: string): string {
  return new Date(iso).toLocaleString('en-US', {
    month: 'short',
    day: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  });
}

export function timeAgo(iso: string): string {
  const seconds = Math.floor((Date.now() - new Date(iso).getTime()) / 1000);
  if (seconds < 60) return 'just now';
  const minutes = Math.floor(seconds / 60);
  if (minutes < 60) return `${minutes}m ago`;
  const hours = Math.floor(minutes / 60);
  if (hours < 24) return `${hours}h ago`;
  const days = Math.floor(hours / 24);
  return `${days}d ago`;
}
