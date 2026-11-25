import type { HomeFeed } from '@/modules/home/types';
/**
 * In-memory mock database, seeded with the people and trips from the mockup
 * (workspace/UI design). Saved to localStorage so a reload keeps what you did;
 * run `window.__resetMockDb()` in the console to start over.
 */
import type { UserBrief } from '@/shared/types/domain';
import type { CurrentUser } from '@/modules/auth/types';
import type { ChatMessage } from '@/modules/chat/types';
import type { Bank, BankAccount } from '@/modules/profile/types';
import type { ReferenceTripCard } from '@/modules/community/types';
import type { KeptPlan, ItineraryDay } from '@/modules/plans/types';
import type { AppNotification } from '@/modules/notifications/types';
import type { TravelPreferences } from '@/modules/preferences/types';
import type {
  Invitation,
  InviteLinkPreview,
} from '@/modules/invitations/types';
import type {
  Declaration,
  MemberDeclaration,
} from '@/modules/declarations/types';
import type {
  Trip,
  Contact,
  TripMember,
  LedgerSummary,
  PendingInvitation,
} from '@/modules/trips/types';

import { inDays, minutesAgo } from './http';

const IMG = '/images/places';

type MockUser = CurrentUser & { password: null | string };

const brief = (u: MockUser): UserBrief => ({
  id: u.id,
  fullName: u.fullName,
  avatarUrl: u.avatarUrl,
});

const person = (id: string, fullName: string, email: string): MockUser => ({
  id,
  email,
  fullName,
  phone: null,
  adminRoles: [],
  onboarded: true,
  avatarUrl: null,
  hasPassword: true,
  googleEmail: null,
  tourCompleted: true,
  termsAccepted: true,
  password: 'hoguom2026',
});

const seed = () => {
  const khanh: MockUser = {
    ...person('u-khanh', 'Nguyễn Khánh', 'khanh.nguyen@gmail.com'),
    phone: '0912 345 678',
    googleEmail: 'khanh.nguyen@gmail.com',
  };
  const minhAnh = person('u-minhanh', 'Minh Anh', 'minhanh@gmail.com');
  const linhHa = person('u-linhha', 'Linh Hà', 'linh.ha@gmail.com');
  const quan = person('u-quan', 'Quân Trần', 'quan.tran@gmail.com');
  const thuHa = person('u-thuha', 'Thu Hà', 'thu.ha@gmail.com');
  const tung = person('u-tung', 'Tùng Gia', 'tung.gia@gmail.com');
  const others = [
    // Agreed to an older terms version: must agree again on sign-in (UC-01-0002 2.1).
    {
      ...person('u-hoanganh', 'Hoàng Anh', 'hoang.anh@gmail.com'),
      termsAccepted: false,
    },
    person('u-maitrang', 'Mai Trang', 'mai.trang@outlook.com'),
    person('u-phucdo', 'Phúc Đỗ', 'phuc.do@gmail.com'),
    person('u-vyle', 'Vy Lê', 'vy.le@gmail.com'),
  ];
  const users = [khanh, minhAnh, linhHa, quan, thuHa, tung, ...others];

  const hoGuomMembers = [minhAnh, khanh, linhHa, quan].map(brief);

  const trips: Trip[] = [
    {
      id: 't-hoguom',
      archived: false,
      keptPlanCount: 2,
      myRole: 'deputy',
      hasUnread: false,
      confirmedCount: 2,
      status: 'planning',
      location: 'Hà Nội',
      endDate: inDays(3),
      startDate: inDays(2),
      myDeclaration: 'draft',
      members: hoGuomMembers,
      name: 'Hồ Gươm 2 ngày 1 đêm',
      lastActivityAt: minutesAgo(4),
      coverUrl: `${IMG}/thap-rua.jpg`,
      sourceGroupName: 'Hội bạn Bách Khoa',
      lastMessage: { authorName: 'Minh Anh', text: 'Nhớ mang áo mưa nha' },
      description:
        'Hai ngày quanh Hồ Gươm: di tích buổi sáng, ăn uống phố cổ, tối ra phố đi bộ.',
    },
    {
      endDate: null,
      startDate: null,
      hasUnread: true,
      archived: false,
      id: 't-longbien',
      myRole: 'leader',
      keptPlanCount: 0,
      confirmedCount: 2,
      status: 'planning',
      location: 'Hà Nội',
      myDeclaration: 'none',
      sourceGroupName: null,
      lastActivityAt: minutesAgo(90),
      name: 'Sáng sớm cầu Long Biên',
      coverUrl: `${IMG}/o-quan-chuong.jpg`,
      members: [khanh, minhAnh, thuHa].map(brief),
      lastMessage: { authorName: 'Bạn', text: 'ai dậy nổi 5h không' },
      description:
        'Ngắm bình minh trên cầu Long Biên rồi ăn sáng chợ Long Biên.',
    },
    {
      id: 't-bome',
      status: 'ended',
      archived: false,
      myRole: 'leader',
      keptPlanCount: 1,
      hasUnread: false,
      confirmedCount: 3,
      lastMessage: null,
      location: 'Hà Nội',
      endDate: inDays(-20),
      sourceGroupName: null,
      startDate: inDays(-20),
      myDeclaration: 'confirmed',
      name: 'Đưa bố mẹ đi xem hát',
      coverUrl: `${IMG}/mua-roi-nuoc.jpg`,
      lastActivityAt: minutesAgo(60 * 24 * 20),
      members: [khanh, thuHa, tung].map(brief),
      description: 'Xem múa rối nước rồi ăn tối quanh hồ.',
    },
  ];

  const members: Record<string, TripMember[]> = {
    't-longbien': [
      { role: 'leader', user: brief(khanh), declaration: 'none' },
      { role: 'member', user: brief(minhAnh), declaration: 'confirmed' },
      { role: 'member', user: brief(thuHa), declaration: 'confirmed' },
    ].map(m => ({ ...m, joinedAt: minutesAgo(60 * 50) })) as TripMember[],
    't-bome': [
      { role: 'leader', user: brief(khanh), declaration: 'confirmed' },
      { role: 'member', user: brief(thuHa), declaration: 'confirmed' },
      { role: 'member', user: brief(tung), declaration: 'confirmed' },
    ].map(m => ({ ...m, joinedAt: minutesAgo(60 * 24 * 30) })) as TripMember[],
    't-hoguom': [
      { role: 'leader', user: brief(minhAnh), declaration: 'confirmed' },
      { role: 'deputy', user: brief(khanh), declaration: 'draft' },
      { role: 'member', user: brief(linhHa), declaration: 'confirmed' },
      { role: 'member', user: brief(quan), declaration: 'none' },
    ].map(m => ({ ...m, joinedAt: minutesAgo(60 * 26) })) as TripMember[],
  };

  const invitations: (Invitation & { inviteeId: string })[] = [
    {
      id: 'inv-ankhuya',
      inviteeId: 'u-khanh',
      inviter: brief(tung),
      createdAt: minutesAgo(45),
      joinedMembers: [tung, minhAnh, quan].map(brief),
      trip: {
        endDate: null,
        id: 't-ankhuya',
        startDate: null,
        name: 'Ăn khuya phố cổ',
        location: 'Phố cổ, Hà Nội',
        coverUrl: `${IMG}/an-vat-via-he.jpg`,
        timeLabel: `Tối thứ 7, ${formatDm(inDays(9))}`,
      },
    },
  ];

  /** Trip the user can join from the invitation above. */
  const pendingTrips: Trip[] = [
    {
      endDate: null,
      id: 't-ankhuya',
      startDate: null,
      hasUnread: true,
      archived: false,
      myRole: 'member',
      keptPlanCount: 0,
      confirmedCount: 1,
      status: 'planning',
      myDeclaration: 'none',
      sourceGroupName: null,
      name: 'Ăn khuya phố cổ',
      location: 'Phố cổ, Hà Nội',
      lastActivityAt: minutesAgo(20),
      coverUrl: `${IMG}/an-vat-via-he.jpg`,
      members: [tung, minhAnh, quan].map(brief),
      description: 'Tối thứ 7 đi ăn khuya quanh phố cổ.',
      lastMessage: { authorName: 'Tùng', text: 'ốc Đinh Liệt nhé?' },
    },
  ];

  const inviteLinks: Record<string, InviteLinkPreview> = {
    HK7Q2: {
      code: 'HK7Q2',
      expired: false,
      inviter: brief(minhAnh),
      joinedMembers: [minhAnh, linhHa, quan].map(brief),
      trip: {
        id: 't-hoguom',
        location: 'Hà Nội',
        endDate: inDays(3),
        startDate: inDays(2),
        name: 'Hồ Gươm 2 ngày 1 đêm',
        coverUrl: `${IMG}/thap-rua.jpg`,
      },
    },
  };

  const tripInvitations: Record<string, PendingInvitation[]> = {
    't-hoguom': [
      {
        id: 'pi-1',
        kind: 'email',
        expiresAt: inDaysIso(2),
        label: 'hoang.phuc@gmail.com',
      },
      {
        id: 'pi-2',
        kind: 'link',
        usedCount: 2,
        expiresAt: inDaysIso(6),
        label: 'Liên kết harmotrek.app/m/HK7Q2',
      },
    ],
  };

  const plans: Record<string, KeptPlan[]> = {
    't-hoguom': [
      {
        label: 'A',
        dayCount: 2,
        id: 'plan-a',
        fitScore: 86,
        stopCount: 11,
        walkingKm: 6.8,
        keptBy: brief(minhAnh),
        costPerPerson: 1_050_000,
        title: 'Di sản và ẩm thực',
      },
      {
        label: 'B',
        dayCount: 2,
        id: 'plan-b',
        fitScore: 71,
        stopCount: 9,
        walkingKm: 5.2,
        keptBy: brief(linhHa),
        costPerPerson: 1_250_000,
        title: 'Ăn chơi buổi tối',
      },
    ],
  };

  const stop = (
    order: number,
    time: string,
    placeName: string,
    detail: string,
    img: string,
    mapX: number,
    mapY: number
  ) => ({
    mapX,
    mapY,
    time,
    order,
    detail,
    placeName,
    id: `s-${order}`,
    imageUrl: `${IMG}/${img}.jpg`,
  });

  const itineraries: Record<string, ItineraryDay[]> = {
    'plan-b': [
      {
        date: inDays(2),
        stops: [
          stop(
            1,
            '10:00',
            'Cà phê trứng',
            'Bắt đầu muộn · 45 phút',
            'ca-phe-trung',
            38,
            26
          ),
          stop(
            2,
            '12:00',
            'Bún chả Hàng Mành',
            'Đi bộ 6 phút',
            'bun-cha',
            30,
            18
          ),
          stop(3, '15:00', 'Nhà hát Lớn', 'Taxi 8 phút', 'nha-hat-lon', 70, 62),
          stop(
            4,
            '18:30',
            'Múa rối nước Thăng Long',
            'Suất 18:30',
            'mua-roi-nuoc',
            56,
            40
          ),
          stop(
            5,
            '20:30',
            'Ăn vặt Đinh Liệt',
            'Đi bộ 5 phút · mở tới 23:00',
            'an-vat-via-he',
            44,
            30
          ),
        ],
      },
    ],
    'plan-a': [
      {
        date: inDays(2),
        stops: [
          stop(
            1,
            '07:30',
            'Đền Ngọc Sơn',
            'Di tích · 45 phút · qua cầu Thê Húc',
            'cau-the-huc',
            46,
            34
          ),
          stop(
            2,
            '09:00',
            'Cà phê trứng',
            'Đi bộ 8 phút · 550 m',
            'ca-phe-trung',
            38,
            26
          ),
          stop(
            3,
            '11:30',
            'Bún chả Hàng Mành',
            'Xe điện phố cổ 10 phút',
            'bun-cha',
            30,
            18
          ),
          stop(
            4,
            '14:00',
            'Nhà thờ Lớn',
            'Đi bộ 12 phút · nghỉ trà chanh',
            'nha-tho-lon',
            28,
            50
          ),
          stop(
            5,
            '16:00',
            'Nhà hát Lớn',
            'Xe điện 8 phút · tour 60 phút',
            'nha-hat-lon',
            70,
            62
          ),
          stop(
            6,
            '19:00',
            'Phố đi bộ Hồ Gươm',
            'Đi bộ 10 phút · mở tới 24:00',
            'ho-hoan-kiem',
            52,
            46
          ),
          stop(
            7,
            '21:00',
            'Phố đường tàu',
            'Taxi 7 phút · cà phê đêm',
            'pho-duong-tau',
            18,
            70
          ),
        ],
      },
      {
        date: inDays(3),
        stops: [
          stop(1, '08:00', 'Phở Bát Đàn', 'Ăn sáng · 30 phút', 'pho', 26, 22),
          stop(
            2,
            '09:30',
            'Văn Miếu',
            'Taxi 10 phút · 60 phút',
            'dai-noi-hue',
            10,
            60
          ),
          stop(
            3,
            '11:30',
            'Ô Quan Chưởng',
            'Taxi 12 phút · chụp ảnh',
            'o-quan-chuong',
            40,
            10
          ),
          stop(
            4,
            '15:00',
            'Múa rối nước Thăng Long',
            'Đi bộ 10 phút · suất 15:00',
            'mua-roi-nuoc',
            56,
            40
          ),
        ],
      },
    ],
  };

  const myDeclarations: Record<string, Declaration> = {
    't-hoguom': {
      note: '',
      status: 'draft',
      walking: 'about_3km',
      budgetPerDay: 800_000,
      freeDates: [inDays(2), inDays(3)],
      constraints: ['before_22h', 'avoid_crowds'],
      prefilledFrom: { preferences: true, commandAt: minutesAgo(80) },
      places: [
        {
          placeId: 'p-phodibo',
          priority: 'preferred',
          name: 'Phố đi bộ Hồ Gươm',
        },
      ],
      shared: {
        places: false,
        walking: true,
        freeDates: true,
        constraints: false,
        budgetPerDay: false,
      },
    },
  };

  const otherDeclarations: Record<string, MemberDeclaration[]> = {
    't-hoguom': [
      {
        isMe: false,
        status: 'confirmed',
        user: brief(minhAnh),
        privateSummary: 'Ngân sách giữ riêng',
        sharedSummary: 'rảnh cả 2 ngày · đi bộ 5 km',
      },
      {
        isMe: false,
        status: 'confirmed',
        user: brief(linhHa),
        privateSummary: 'Ngân sách, giới hạn đi bộ giữ riêng',
        sharedSummary: 'chỉ rảnh thứ 7 · #Cà phê trứng (Bắt buộc)',
      },
      {
        isMe: false,
        status: 'none',
        user: brief(quan),
        sharedSummary: null,
        privateSummary: null,
      },
    ],
  };

  const khanhBrief = brief(khanh);
  const messages: Record<string, ChatMessage[]> = {
    't-hoguom': [
      {
        id: 'm-1',
        kind: 'event',
        sentAt: minutesAgo(60 * 25 + 30),
        text: 'Minh Anh đã tạo chuyến đi và mời 3 người từ nhóm Hội bạn Bách Khoa',
      },
      {
        id: 'm-2',
        kind: 'text',
        author: brief(minhAnh),
        sentAt: minutesAgo(60 * 25),
        text: 'Cuối tuần này đi Hoàn Kiếm nhé mọi người! Ai muốn gì thì khai báo ở tab Khai báo, thông tin riêng sẽ được giữ kín.',
      },
      {
        id: 'm-3',
        kind: 'text',
        author: brief(linhHa),
        sentAt: minutesAgo(60 * 24 + 52),
        text: 'Mình nhất định phải thử #[Cà phê trứng](place:p-caphetrung), còn lại tùy mọi người.',
      },
      {
        id: 'm-4',
        kind: 'private_request',
        sentAt: minutesAgo(60 * 24 + 40),
        command:
          '/khai-bao ngân sách 800k/ngày, đi bộ tối đa 3 km, rảnh cả 2 ngày',
        reply: {
          type: 'declaration',
          declaration: myDeclarations['t-hoguom']!,
        },
      },
      {
        id: 'm-5',
        kind: 'private_suggestion',
        sentAt: minutesAgo(60 * 24 + 38),
        note: 'Đã thêm vào yêu cầu của bạn (Ưu tiên)',
        text: 'Phố đi bộ Hồ Gươm mở từ tối thứ 6 đến hết Chủ nhật, nên tối thứ 7 nhóm có thể ghé.',
      },
      {
        id: 'm-6',
        kind: 'poll',
        closed: false,
        votedCount: 3,
        memberCount: 4,
        multiple: false,
        pollId: 'poll-1',
        author: brief(minhAnh),
        sentAt: minutesAgo(120),
        question: 'Tối thứ 7 ăn gì trước khi ra phố đi bộ?',
        options: [
          { votes: 2, id: 'o-1', votedByMe: true, label: 'Bún chả Hàng Mành' },
          { votes: 1, id: 'o-2', votedByMe: false, label: 'Phở Bát Đàn' },
          { votes: 0, id: 'o-3', votedByMe: false, label: 'Ốc phố cổ' },
        ],
      },
      {
        id: 'm-7',
        kind: 'plan_kept',
        sentAt: minutesAgo(60),
        author: brief(minhAnh),
        plan: plans['t-hoguom']![0]!,
      },
      {
        id: 'm-8',
        kind: 'text',
        edited: true,
        author: brief(quan),
        sentAt: minutesAgo(15),
        text: 'Chọn quán nào ngồi đủ 4 người là được, tầm 9h sáng cho đỡ đông.',
        replyTo: {
          id: 'm-3',
          authorName: 'Linh Hà',
          text: 'Mình nhất định phải thử #Cà phê trứng…',
        },
      },
      {
        text: '',
        id: 'm-9',
        kind: 'text',
        deleted: true,
        author: brief(linhHa),
        sentAt: minutesAgo(8),
      },
      {
        id: 'm-10',
        kind: 'text',
        author: khanhBrief,
        sentAt: minutesAgo(4),
        text: 'Mình duyệt A nhé, nhưng chiều thứ 7 nên có chỗ ngồi nghỉ.',
      },
    ],
  };

  const ledger: Record<string, LedgerSummary> = {
    't-hoguom': {
      memberCount: 4,
      expenseCount: 2,
      contributedCount: 3,
      expenseTotal: 360_000,
      fundBalance: 1_200_000,
      fundHolder: brief(minhAnh),
    },
  };

  const notifications: Record<string, AppNotification[]> = {
    'u-khanh': [
      {
        id: 'n-1',
        read: false,
        kind: 'invitation',
        actor: brief(tung),
        link: '/invitations',
        createdAt: minutesAgo(45),
        text: 'Tùng Gia mời bạn tham gia **Ăn khuya phố cổ**',
      },
      {
        id: 'n-2',
        read: false,
        kind: 'plan_kept',
        actor: brief(minhAnh),
        link: '/trips/t-hoguom',
        createdAt: minutesAgo(60),
        text: 'Minh Anh đã giữ **Phương án A · Di sản & ẩm thực** trong Hồ Gươm 2 ngày 1 đêm',
      },
      {
        id: 'n-3',
        read: false,
        actor: brief(thuHa),
        createdAt: minutesAgo(180),
        kind: 'declaration_reminder',
        link: '/trips/t-longbien?tab=declare',
        text: 'Thu Hà nhắc bạn khai báo cho **Sáng sớm cầu Long Biên**',
      },
      {
        id: 'n-4',
        read: true,
        kind: 'poll',
        actor: brief(minhAnh),
        link: '/trips/t-hoguom',
        createdAt: minutesAgo(200),
        text: 'Minh Anh tạo bình chọn **Tối thứ 7 ăn gì trước khi ra phố đi bộ?**',
      },
    ],
  };

  const preferences: Record<string, TravelPreferences> = {
    'u-khanh': {
      pace: 'moderate',
      avoid: ['crowded'],
      walking: 'about_3km',
      spending: 'moderate',
      foods: ['pho', 'egg_coffee', 'spicy_ok'],
      places: ['temples', 'old_quarter_night', 'traditional_arts'],
    },
  };

  const bankAccounts: Record<string, BankAccount> = {
    'u-khanh': {
      bankBin: '970436',
      accountHolder: 'NGUYEN KHANH',
      accountNumber: '0011003456789',
    },
  };

  return {
    users,
    trips,
    plans,
    ledger,
    members,
    messages,
    inviteLinks,
    invitations,
    itineraries,
    preferences,
    bankAccounts,
    pendingTrips,
    notifications,
    myDeclarations,
    tripInvitations,
    otherDeclarations,
    /** Active invite link per trip (UC-04-0002: at most one). */
    inviteLinkByTrip: {} as Record<string, { code: string; expiresAt: string }>,
    /** Trips by user: which trip ids each user belongs to. */
    membership: {
      'u-khanh': ['t-hoguom', 't-longbien', 't-bome'],
    } as Record<string, string[]>,
    /** Accepted friendships, both directions stored once as a pair (UC-02-0004…0007). */
    friendships: [
      ['u-khanh', 'u-minhanh', minutesAgo(60 * 24 * 400)],
      ['u-khanh', 'u-linhha', minutesAgo(60 * 24 * 380)],
      ['u-khanh', 'u-quan', minutesAgo(60 * 24 * 350)],
      ['u-khanh', 'u-thuha', minutesAgo(60 * 24 * 300)],
      ['u-khanh', 'u-tung', minutesAgo(60 * 24 * 20)],
    ] as [string, string, string][],
    /** Pending requests: from → to. At most one relation per pair (FR-100). */
    friendRequests: [
      {
        id: 'fr-1',
        toId: 'u-khanh',
        fromId: 'u-phucdo',
        createdAt: minutesAgo(60 * 5),
      },
      {
        id: 'fr-2',
        fromId: 'u-khanh',
        toId: 'u-maitrang',
        createdAt: minutesAgo(60 * 30),
      },
    ] as { id: string; toId: string; fromId: string; createdAt: string }[],
  };
};

function formatDm(iso: string) {
  const [, m, d] = iso.split('-');
  return `${d}/${m}`;
}

function inDaysIso(n: number) {
  return new Date(Date.now() + n * 86_400_000).toISOString();
}

export const BANKS: Bank[] = [
  { code: 'VCB', bin: '970436', shortName: 'Vietcombank' },
  { code: 'ICB', bin: '970415', shortName: 'VietinBank' },
  { code: 'BIDV', bin: '970418', shortName: 'BIDV' },
  { code: 'VBA', bin: '970405', shortName: 'Agribank' },
  { code: 'TCB', bin: '970407', shortName: 'Techcombank' },
  { code: 'MB', bin: '970422', shortName: 'MB Bank' },
  { code: 'VPB', bin: '970432', shortName: 'VPBank' },
  { code: 'TPB', bin: '970423', shortName: 'TPBank' },
  { code: 'ACB', bin: '970416', shortName: 'ACB' },
];

export const REFERENCE_TRIPS: ReferenceTripCard[] = [
  {
    id: 'ref-1',
    walkingKm: 4,
    stopCount: 6,
    costPerPerson: 350_000,
    durationLabel: '1 ngày',
    coverUrl: `${IMG}/cau-the-huc.jpg`,
    title: 'Một ngày tham quan quanh Hồ Gươm',
  },
  {
    id: 'ref-2',
    stopCount: 11,
    durationLabel: '2 ngày',
    costPerPerson: 1_050_000,
    title: '2 ngày phố cổ và ăn đêm',
    coverUrl: `${IMG}/pho-duong-tau.jpg`,
  },
  {
    id: 'ref-3',
    stopCount: 4,
    costPerPerson: 250_000,
    durationLabel: 'Buổi tối',
    title: 'Tối thứ 7 ở phố đi bộ',
    coverUrl: `${IMG}/thap-rua-dem.jpg`,
  },
];

export const HOME_EXTRAS: Pick<
  HomeFeed,
  'nearby' | 'comingSoon' | 'ideaSuggestions'
> = {
  comingSoon: ['Ninh Bình', 'Huế', 'Phú Quốc'],
  ideaSuggestions: [
    'ăn phố cổ',
    'dạo phố đi bộ',
    'tham quan quanh Hồ Gươm',
    'cà phê ngắm hồ',
  ],
  nearby: [
    {
      id: 'np-1',
      name: 'Múa rối nước',
      note: 'Suất diễn 18:30',
      imageUrl: `${IMG}/mua-roi-nuoc.jpg`,
    },
    {
      id: 'np-2',
      note: 'Mở tới 23:00',
      name: 'Ăn vặt Đinh Liệt',
      imageUrl: `${IMG}/an-vat-via-he.jpg`,
    },
    {
      id: 'np-3',
      name: 'Ô Quan Chưởng',
      note: 'Chụp ảnh lúc hoàng hôn',
      imageUrl: `${IMG}/o-quan-chuong.jpg`,
    },
    {
      id: 'np-4',
      note: 'Ngắm từ bờ hồ',
      name: 'Tháp Rùa về đêm',
      imageUrl: `${IMG}/thap-rua-dem.jpg`,
    },
  ],
};

export const COVER_CHOICES = [
  `${IMG}/thap-rua.jpg`,
  `${IMG}/cau-the-huc.jpg`,
  `${IMG}/pho-duong-tau.jpg`,
  `${IMG}/nha-hat-lon.jpg`,
  `${IMG}/ho-hoan-kiem.jpg`,
];

export const CONTACT_EXTRA: Record<string, Partial<Contact>> = {
  'u-phucdo': { pendingInvite: true },
};

type Db = ReturnType<typeof seed>;
const STORAGE_KEY = 'harmotrek.mockdb.v1';

const load = (): Db => {
  if (typeof window !== 'undefined') {
    const saved = window.localStorage.getItem(STORAGE_KEY);
    if (saved) {
      try {
        return JSON.parse(saved) as Db;
      } catch {
        /* fall through to a fresh seed */
      }
    }
  }
  return seed();
};

export const db: Db = load();

/** Call after every write. */
export const persist = () => {
  if (typeof window === 'undefined') return;
  window.localStorage.setItem(STORAGE_KEY, JSON.stringify(db));
};

export const resetDb = () => {
  window.localStorage.removeItem(STORAGE_KEY);
  Object.assign(db, seed());
};

export const findUser = (userId?: string) =>
  db.users.find(u => u.id === userId);

export const toBrief = brief;

export const publicUser = (u: MockUser): CurrentUser => {
  // eslint-disable-next-line @typescript-eslint/no-unused-vars
  const { password, ...rest } = u;
  return rest;
};

export type { MockUser };
