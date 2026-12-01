import type { HomeFeed } from '@/modules/home/types';
/**
 * In-memory mock database, seeded with the people and trips from the mockup
 * (workspace/UI design). Saved to localStorage so a reload keeps what you did;
 * run `window.__resetMockDb()` in the console to start over.
 */
import type { UserBrief } from '@/shared/types/domain';
import type { CurrentUser } from '@/modules/auth/types';
import type { ChatMessage } from '@/modules/chat/types';
import type { PlaceProposal } from '@/modules/community/types';
import type { Bank, BankAccount } from '@/modules/profile/types';
import type { KeptPlan, ItineraryDay } from '@/modules/plans/types';
import type { AppNotification } from '@/modules/notifications/types';
import type { TravelPreferences } from '@/modules/preferences/types';
import type { Adjustment, TrackingSettings } from '@/modules/tracking/types';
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
import { seedReferences } from './fixtures/referenceTrips';
import { TEMPLATES, buildDays } from './fixtures/planTemplates';

const IMG = '/images/places';

type MockUser = CurrentUser & { password: null | string };

const brief = (u: MockUser): UserBrief => ({
  id: u.id,
  fullName: u.fullName,
  username: u.username,
  avatarUrl: u.avatarUrl,
});

/** Default tên tài khoản from the email (UC-02-0002), unique among `taken`. */
export const usernameFromEmail = (email: string, taken: string[] = []) => {
  const base =
    (email.split('@')[0] ?? '')
      .normalize('NFD')
      .replace(/[\u0300-\u036f]/g, '')
      .toLowerCase()
      .replace(/[^a-z0-9._]/g, '')
      .slice(0, 26) || 'user';
  let name = base.length < 3 ? `${base}_hm` : base;
  for (let i = 2; taken.includes(name); i++) name = `${base}${i}`;
  return name;
};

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
  username: usernameFromEmail(email),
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
      endDate: inDays(4),
      startDate: inDays(2),
      myDeclaration: 'draft',
      members: hoGuomMembers,
      location: 'Sa Pa, Lào Cai',
      name: 'Sa Pa 3 ngày 2 đêm',
      coverUrl: `${IMG}/sa-pa.jpg`,
      lastActivityAt: minutesAgo(4),
      sourceGroupName: 'Hội bạn Bách Khoa',
      description:
        'Xe giường nằm từ Hà Nội, lên Fansipan, đi bộ bản Cát Cát và ăn lẩu cá hồi.',
      lastMessage: {
        authorName: 'Minh Anh',
        text: 'Nhớ mang áo ấm, trên đỉnh Fansipan chỉ 5 độ',
      },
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
      location: 'Ninh Bình',
      myDeclaration: 'none',
      sourceGroupName: null,
      lastActivityAt: minutesAgo(90),
      name: 'Ninh Bình 2 ngày 1 đêm',
      coverUrl: `${IMG}/trang-an.jpg`,
      members: [khanh, minhAnh, thuHa].map(brief),
      lastMessage: { authorName: 'Bạn', text: 'đi xe khách hay tự lái?' },
      description:
        'Đi thuyền Tràng An, leo Hang Múa ngắm ruộng Tam Cốc, tối ngủ homestay.',
    },
    {
      id: 't-bome',
      status: 'ended',
      archived: false,
      location: 'Huế',
      myRole: 'leader',
      keptPlanCount: 1,
      hasUnread: false,
      confirmedCount: 3,
      lastMessage: null,
      endDate: inDays(-18),
      sourceGroupName: null,
      startDate: inDays(-21),
      name: 'Đưa bố mẹ đi Huế',
      myDeclaration: 'confirmed',
      coverUrl: `${IMG}/dai-noi-hue.jpg`,
      lastActivityAt: minutesAgo(60 * 24 * 20),
      members: [khanh, thuHa, tung].map(brief),
      description: 'Bốn ngày Đại Nội, lăng tẩm và nghe ca Huế trên sông Hương.',
    },
  ];

  // Ongoing trip with a finalized plan (group 08). Khánh is Trưởng nhóm.
  trips.unshift({
    id: 't-phoco',
    archived: false,
    hasUnread: true,
    keptPlanCount: 1,
    myRole: 'leader',
    confirmedCount: 3,
    status: 'ongoing',
    endDate: inDays(3),
    startDate: inDays(0),
    sourceGroupName: null,
    myDeclaration: 'confirmed',
    name: 'Đà Lạt 4 ngày 3 đêm',
    location: 'Đà Lạt, Lâm Đồng',
    coverUrl: `${IMG}/da-lat.jpg`,
    lastActivityAt: minutesAgo(12),
    members: [khanh, minhAnh, linhHa].map(brief),
    lastMessage: {
      authorName: 'Linh Hà',
      text: 'Đã gửi một đề xuất điều chỉnh',
    },
    description:
      'Săn mây Cầu Đất, đạp vịt hồ Tuyền Lâm, cà phê đồi thông và chợ đêm Đà Lạt.',
  });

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
    't-phoco': [
      { role: 'leader', user: brief(khanh), declaration: 'confirmed' },
      { role: 'deputy', user: brief(minhAnh), declaration: 'confirmed' },
      { role: 'member', user: brief(linhHa), declaration: 'confirmed' },
    ].map(m => ({ ...m, joinedAt: minutesAgo(60 * 24 * 6) })) as TripMember[],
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
        name: 'Phú Quốc 4 ngày 3 đêm',
        coverUrl: `${IMG}/phu-quoc.jpg`,
        location: 'Phú Quốc, Kiên Giang',
        timeLabel: `Dự kiến từ ${formatDm(inDays(30))}`,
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
      name: 'Phú Quốc 4 ngày 3 đêm',
      lastActivityAt: minutesAgo(20),
      coverUrl: `${IMG}/phu-quoc.jpg`,
      location: 'Phú Quốc, Kiên Giang',
      members: [tung, minhAnh, quan].map(brief),
      description:
        'Bay vào Phú Quốc nghỉ hè: lặn ngắm san hô, cáp treo Hòn Thơm, chợ đêm.',
      lastMessage: {
        authorName: 'Tùng',
        text: 'vé máy bay tháng sau đang rẻ nè',
      },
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
        endDate: inDays(4),
        startDate: inDays(2),
        location: 'Sa Pa, Lào Cai',
        name: 'Sa Pa 3 ngày 2 đêm',
        coverUrl: `${IMG}/sa-pa.jpg`,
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
    't-phoco': [
      {
        label: 'A',
        dayCount: 2,
        fitScore: 88,
        stopCount: 9,
        walkingKm: 5.4,
        finalized: true,
        id: 'plan-phoco',
        keptBy: brief(minhAnh),
        costPerPerson: 560_000,
        title: TEMPLATES[0]!.title,
      },
    ],
    't-bome': [
      {
        label: 'A',
        dayCount: 3,
        fitScore: 90,
        stopCount: 7,
        walkingKm: 4.2,
        id: 'plan-bome',
        finalized: true,
        keptBy: brief(khanh),
        costPerPerson: 2_400_000,
        title: 'Cố đô thong thả cho bố mẹ',
      },
    ],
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

  const phocoDays = buildDays(TEMPLATES[0]!.days, [inDays(0), inDays(1)], 'pc');
  const itineraries: Record<string, ItineraryDay[]> = {
    'plan-phoco': phocoDays,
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
    'plan-bome': [
      {
        date: inDays(-21),
        stops: [
          {
            order: 1,
            mapX: 30,
            mapY: 40,
            time: '08:30',
            id: 'hb--21-0',
            placeName: 'Đại Nội Huế',
            detail: 'Đi xích lô vòng ngoài',
          },
          {
            order: 2,
            mapX: 45,
            mapY: 48,
            time: '15:00',
            id: 'hb--21-1',
            placeName: 'Chùa Thiên Mụ',
            detail: 'Ngắm hoàng hôn sông Hương',
          },
          {
            order: 3,
            mapX: 60,
            mapY: 56,
            time: '19:30',
            id: 'hb--21-2',
            detail: 'Thuyền rồng',
            placeName: 'Ca Huế trên sông Hương',
          },
        ],
      },
      {
        date: inDays(-20),
        stops: [
          {
            order: 1,
            mapX: 30,
            mapY: 40,
            time: '09:00',
            id: 'hb--20-0',
            placeName: 'Lăng Khải Định',
            detail: 'Ít bậc thang ở lối phụ',
          },
          {
            order: 2,
            mapX: 45,
            mapY: 48,
            time: '12:00',
            id: 'hb--20-1',
            placeName: 'Bún bò Huế',
            detail: 'Quán gần chợ Đông Ba',
          },
        ],
      },
      {
        date: inDays(-19),
        stops: [
          {
            order: 1,
            mapX: 30,
            mapY: 40,
            time: '08:30',
            id: 'hb--19-0',
            placeName: 'Lăng Tự Đức',
            detail: 'Đi chậm, nhiều bóng mát',
          },
          {
            order: 2,
            mapX: 45,
            mapY: 48,
            time: '11:30',
            id: 'hb--19-1',
            placeName: 'Chợ Đông Ba',
            detail: 'Mua mè xửng về',
          },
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
  const linhAdjustment: Adjustment = {
    note: null,
    id: 'adj-1',
    reason: 'tired',
    date: inDays(0),
    status: 'pending',
    author: brief(linhHa),
    createdAt: minutesAgo(12),
    scope: 'Từ 14:00 hôm nay · 3 điểm còn lại',
    changes: [
      { kind: 'remove', text: 'Bỏ Nhà hát Lớn Hà Nội (16:00)' },
      { kind: 'move', text: 'Nhà thờ Lớn dời sang 14:30' },
    ],
    stops: phocoDays[0]!.stops
      .filter(x => x.placeId !== 'p-nhahatlon')
      .slice(3)
      .map(x =>
        x.placeId === 'p-nhatholon'
          ? { ...x, time: '14:30', leaveTime: '15:00' }
          : x
      ),
  };

  const messages: Record<string, ChatMessage[]> = {
    't-phoco': [
      {
        id: 'mp-1',
        kind: 'event',
        sentAt: minutesAgo(60 * 24 * 2),
        text: 'Nguyễn Khánh đã chốt Phương án A · Di sản buổi sáng, cà phê buổi chiều làm lịch trình của chuyến đi',
      },
      {
        id: 'mp-2',
        kind: 'text',
        author: brief(minhAnh),
        sentAt: minutesAgo(40),
        text: 'Mọi người tập trung ở cầu Thê Húc nhé',
      },
      {
        id: 'mp-3',
        kind: 'adjustment',
        author: brief(linhHa),
        sentAt: minutesAgo(12),
        adjustment: {
          id: 'adj-1',
          status: 'pending',
          scope: linhAdjustment.scope,
          changes: linhAdjustment.changes,
        },
      },
    ],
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
        text: 'Tùng Gia mời bạn tham gia **Phú Quốc 4 ngày 3 đêm**',
      },
      {
        id: 'n-2',
        read: false,
        kind: 'plan_kept',
        actor: brief(minhAnh),
        link: '/trips/t-hoguom',
        createdAt: minutesAgo(60),
        text: 'Minh Anh đã giữ **Phương án A · Di sản & ẩm thực** trong Sa Pa 3 ngày 2 đêm',
      },
      {
        id: 'n-3',
        read: false,
        actor: brief(thuHa),
        createdAt: minutesAgo(180),
        kind: 'declaration_reminder',
        link: '/trips/t-longbien/declare',
        text: 'Thu Hà nhắc bạn khai báo cho **Ninh Bình 2 ngày 1 đêm**',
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
    /** Public reference trips (UC-09-0002…0005). */
    referenceTrips: seedReferences(),
    inviteLinkByTrip: {} as Record<string, { code: string; expiresAt: string }>,
    /** Adjustment proposals per trip (UC-08-0003/0004). */
    adjustments: { 't-phoco': [linhAdjustment] } as Record<
      string,
      Adjustment[]
    >,
    /** Trips by user: which trip ids each user belongs to. */
    membership: {
      'u-khanh': ['t-phoco', 't-hoguom', 't-longbien', 't-bome'],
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
    /** Per user: tracking settings and confirmed arrivals by trip (UC-08-0001/0002). */
    tracking: {
      // Khánh already reached this morning's stops (demo of the live screen).
      'u-khanh': {
        settings: { gps: true, hints: true, radiusM: 100, remindMinutes: 15 },
        arrived: {
          't-phoco': phocoDays[0]!.stops
            .filter(x => x.time < new Date().toTimeString().slice(0, 5))
            .map(x => x.id),
        },
      },
    } as Record<
      string,
      { settings: TrackingSettings; arrived: Record<string, string[]> }
    >,
    /** Place proposals by user (UC-09-0001), reviewed by a Business Admin. */
    proposals: {
      'u-khanh': [
        {
          mapX: 58,
          mapY: 30,
          id: 'pp-1',
          category: 'cafe',
          status: 'needs_info',
          hours: '7:00 – 23:00',
          cost: '~45.000đ/người',
          address: 'Số 11 Hàng Bè, Hà Nội',
          name: 'Cà phê sân thượng Hàng Bè',
          createdAt: minutesAgo(60 * 24 * 4),
          source: 'Tự đến quán tháng 10/2026',
          photoUrl: '/images/places/ca-phe-trung.jpg',
          note: 'Lối lên ở cuối ngõ, nhìn ra hồ phía xa',
          reason: 'Thiếu giờ mở cửa, ảnh chưa thấy rõ lối lên sân thượng.',
        },
        {
          mapX: 62,
          mapY: 22,
          cost: '',
          note: '',
          hours: '',
          id: 'pp-2',
          source: '',
          category: 'cafe',
          status: 'pending',
          name: 'Gác cà phê Mã Mây',
          address: 'Mã Mây, Hoàn Kiếm',
          createdAt: minutesAgo(60 * 20),
          photoUrl: '/images/places/o-quan-chuong.jpg',
        },
        {
          mapX: 24,
          mapY: 18,
          note: '',
          id: 'pp-3',
          category: 'food',
          status: 'approved',
          hours: '6:00 – 14:00',
          cost: '~50.000đ/người',
          name: 'Bánh cuốn Thanh Vân',
          source: 'Ăn ở đây nhiều lần',
          address: 'Hàng Gà, Hoàn Kiếm',
          photoUrl: '/images/places/pho.jpg',
          createdAt: minutesAgo(60 * 24 * 12),
        },
        {
          mapX: 48,
          mapY: 28,
          cost: '',
          note: '',
          hours: '',
          id: 'pp-4',
          source: '',
          category: 'cafe',
          status: 'rejected',
          name: 'Cà phê Đinh tầng 2',
          createdAt: minutesAgo(60 * 24 * 20),
          address: 'Đinh Tiên Hoàng, Hoàn Kiếm',
          photoUrl: '/images/places/ca-phe-trung.jpg',
          reason: 'Trùng với địa điểm đã có: Cà phê Đinh.',
        },
      ],
    } as Record<string, PlaceProposal[]>,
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

export const HOME_EXTRAS: Pick<
  HomeFeed,
  'nearby' | 'comingSoon' | 'ideaSuggestions'
> = {
  comingSoon: ['Côn Đảo', 'Hà Giang', 'Quy Nhơn'],
  ideaSuggestions: [
    'Đà Lạt 3 ngày 2 đêm',
    'Hạ Long ngủ du thuyền',
    'Hội An dịp lễ',
    'Phú Quốc nghỉ hè',
  ],
  // "Gợi ý cho chuyến tới": destinations in season, not places nearby.
  nearby: [
    {
      id: 'np-1',
      name: 'Hạ Long',
      note: 'Du thuyền · 2 ngày',
      imageUrl: `${IMG}/ha-long.jpg`,
    },
    {
      id: 'np-2',
      name: 'Hội An',
      note: 'Phố đèn lồng · 3 ngày',
      imageUrl: `${IMG}/hoi-an.jpg`,
    },
    {
      id: 'np-3',
      name: 'Tràng An',
      note: 'Đi thuyền · 2 ngày',
      imageUrl: `${IMG}/trang-an.jpg`,
    },
    {
      id: 'np-4',
      name: 'Phú Quốc',
      note: 'Biển xanh · 4 ngày',
      imageUrl: `${IMG}/phu-quoc.jpg`,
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
const STORAGE_KEY = 'harmotrek.mockdb.v6';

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
