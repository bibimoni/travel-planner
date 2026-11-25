import Link from 'next/link';
import Image from 'next/image';
import { ArrowRightIcon } from 'lucide-react';

import { cn } from '@/shared/lib/utils';
import { ROUTES } from '@/shared/constants/routes';
import { Reveal } from '@/shared/components/Reveal';
import { ContentCard } from '@/shared/components/ContentCard';
import { GLASS_SECTION_ATTR } from '@/shared/constants/header';

import { HeroSearch } from './HeroSearch';
import { SiteHeader } from './SiteHeader';
import { HowItWorks } from './HowItWorks';
import { SeasonalPicks } from './SeasonalPicks';

const IMG = '/images/places';

const MAP_PLACES = [
  {
    img: 'cau-the-huc',
    name: 'Cầu Thê Húc & Đền Ngọc Sơn',
    note: 'Mở 7:00–18:00 · ~45 phút · vé 30.000đ',
  },
  {
    img: 'nha-hat-lon',
    name: 'Nhà hát Lớn',
    note: 'Tràng Tiền · cách Hồ Gươm 900 m',
  },
  {
    img: 'nha-tho-lon',
    name: 'Nhà thờ Lớn',
    note: 'Phố Nhà Chung · cách Hồ Gươm 600 m',
  },
];

const FOODS = [
  { img: 'bun-cha', name: 'Bún chả', note: 'Bữa trưa · Hàng Mành · ~60.000đ' },
  { img: 'pho', name: 'Phở bò', note: 'Bữa sáng · Bát Đàn · ~70.000đ' },
  {
    img: 'ca-phe-trung',
    name: 'Cà phê trứng',
    note: 'Buổi chiều · Nguyễn Hữu Huân · ~40.000đ',
  },
];

const MOMENTS = [
  {
    time: '05:45',
    span: 'row-span-2',
    img: 'o-quan-chuong',
    name: 'Tàu qua cầu Long Biên',
  },
  { time: '07:00', img: 'pho-duong-tau', name: 'Xe đạp bán hoa phố cổ' },
  { time: '09:00', img: 'dai-noi-hue', name: 'Nhà tù Hỏa Lò' },
  {
    time: '17:30',
    img: 'nha-tho-lon',
    span: 'row-span-2',
    name: 'Ô Quan Chưởng lúc hoàng hôn',
  },
  { time: '11:00', img: 'o-quan-chuong', name: 'Chợ Đồng Xuân' },
  { time: '18:30', img: 'thap-rua-dem', name: 'Múa rối nước Thăng Long' },
  {
    time: '20:00',
    span: 'col-span-2',
    img: 'thap-rua-dem',
    name: 'Cầu Thê Húc lên đèn',
  },
  { time: '22:00', img: 'mua-roi-nuoc', name: 'Tháp Rùa về đêm' },
  { time: '23:00', img: 'an-vat-via-he', name: 'Ăn vặt vỉa hè' },
];

const REFERENCE = [
  {
    img: 'pho-duong-tau',
    meta: '2 ngày · 11 điểm',
    cost: '~1,2 triệu/người',
    title: '2 ngày phố cổ và ăn đêm',
    route: 'Hàng Mành → Đền Ngọc Sơn → Phố đi bộ → Phố đường tàu',
  },
  {
    img: 'nha-hat-lon',
    meta: '1 ngày · 7 điểm',
    cost: '~450.000đ/người',
    title: 'Một ngày tham quan quanh Hồ Gươm',
    route: 'Nhà thờ Lớn → Tháp Rùa → Đền Ngọc Sơn → Nhà hát Lớn',
  },
  {
    img: 'ca-phe-trung',
    meta: '1 ngày · 5 điểm',
    cost: '~300.000đ/người',
    title: 'Cà phê và phố sách, đi thong thả',
    route: 'Phố sách Đinh Lễ → Nguyễn Hữu Huân → Bờ Hồ',
  },
];

function H2({
  children,
  className,
}: {
  className?: string;
  children: React.ReactNode;
}) {
  return (
    <h2
      className={cn(
        'text-[32px] leading-[1.05] font-bold tracking-[-0.035em] md:text-[44px]',
        className
      )}
    >
      {children}
    </h2>
  );
}

/** Frame `landing`: public page for guests (UC-01). */
export function LandingPage() {
  return (
    <div className='bg-background'>
      <SiteHeader initialVariant='glass' />
      {/* Hero */}
      <section
        {...GLASS_SECTION_ATTR}
        className='relative -mt-[76px] overflow-hidden bg-ink text-white'
      >
        <Image
          fill
          priority
          sizes='100vw'
          className='object-cover'
          src={`${IMG}/thap-rua.jpg`}
          alt='Tháp Rùa và Bưu điện Hà Nội bên Hồ Gươm'
        />
        <div className='absolute inset-0 bg-[linear-gradient(90deg,rgba(8,18,38,0.78)_0%,rgba(8,18,38,0.35)_60%,rgba(8,18,38,0.15)_100%)]' />
        <div className='container-app relative'>
          <div className='flex flex-col gap-6 pt-[calc(76px+6rem)] pb-16 md:pt-[calc(76px+12rem)] md:pb-[70px]'>
            <Reveal>
              <h1 className='text-5xl leading-[0.98] font-bold tracking-[-0.045em] md:text-[72px]'>
                Lịch trình nhóm,
                <br />
                <em className='text-[#FDE68A]'>hợp ý mọi người.</em>
              </h1>
            </Reveal>
            <Reveal delay={150}>
              <p className='max-w-[560px] text-lg text-white/90'>
                Mỗi người nhập ngân sách, sở thích và giới hạn của mình.
                HarmoTrek gợi ý lịch trình phù hợp với cả nhóm, hỗ trợ trong lúc
                đi và giúp chia tiền khi về.
              </p>
            </Reveal>
            <Reveal delay={300}>
              <HeroSearch />
            </Reveal>
          </div>
        </div>
      </section>

      {/* Map */}
      <section
        id='kham-pha'
        className='container-app grid gap-8 py-20 md:grid-cols-[1fr_1.5fr_1fr] md:py-28'
      >
        <Reveal className='space-y-4'>
          <H2>
            Mọi điểm đến,
            <br />
            một bản đồ.
          </H2>
          <p className='text-muted-foreground'>
            Mỗi địa điểm đều có sẵn giờ mở cửa, thời gian tham quan và giá vé.
            HarmoTrek tự tính quãng đường đi bộ giữa các điểm, để lịch trình
            không quá sức với ai trong nhóm.
          </p>
          <Link
            href={ROUTES.AUTH.SIGNUP}
            className='inline-flex items-center gap-1 font-bold text-primary underline'
          >
            Xem bản đồ <ArrowRightIcon className='size-4' />
          </Link>
        </Reveal>
        <Reveal index={1}>
          <ContentCard
            size='lg'
            interactive
            surface='plain'
            aspect='portrait'
            title={MAP_PLACES[0]!.name}
            imageAlt={MAP_PLACES[0]!.name}
            subtitle={MAP_PLACES[0]!.note}
            image={`${IMG}/${MAP_PLACES[0]!.img}.jpg`}
            imageSizes='(min-width: 768px) 40vw, 100vw'
          />
        </Reveal>
        <div className='grid gap-6'>
          {MAP_PLACES.slice(1).map((p, i) => (
            <Reveal key={p.name} index={i + 2}>
              <ContentCard
                interactive
                aspect='video'
                title={p.name}
                surface='plain'
                imageAlt={p.name}
                subtitle={p.note}
                image={`${IMG}/${p.img}.jpg`}
              />
            </Reveal>
          ))}
        </div>
      </section>

      {/* Food */}
      <section className='bg-ink py-20 text-white'>
        <div className='container-app grid items-center gap-8 md:grid-cols-[1fr_2.6fr]'>
          <Reveal className='space-y-4'>
            <H2>
              Quán ngon,
              <br />
              hợp khẩu vị.
            </H2>
            <p className='text-white/75'>
              Ai không ăn cay, ai muốn thử cà phê trứng, cứ nhắn vào hội thoại.
              HarmoTrek chọn quán phù hợp và còn mở cửa vào đúng giờ nhóm ghé.
            </p>
          </Reveal>
          <div className='grid gap-4 sm:grid-cols-3'>
            {FOODS.map((f, i) => (
              <Reveal index={i} key={f.name}>
                <ContentCard
                  interactive
                  tone='inverse'
                  title={f.name}
                  surface='plain'
                  imageAlt={f.name}
                  subtitle={f.note}
                  image={`${IMG}/${f.img}.jpg`}
                />
              </Reveal>
            ))}
          </div>
        </div>
      </section>

      {/* Moments */}
      <section className='container-app py-20 md:py-28'>
        <Reveal className='mb-8 flex flex-col justify-between gap-4 md:flex-row md:items-end'>
          <H2>
            Đến mỗi nơi
            <br />
            vào lúc đẹp nhất.
          </H2>
          <p className='max-w-md text-muted-foreground'>
            Có những thứ chỉ diễn ra vào một giờ nhất định: tàu qua cầu Long
            Biên lúc 5:45, múa rối nước lúc 18:30, cầu Thê Húc lên đèn buổi tối.
            HarmoTrek xếp lịch để nhóm không bỏ lỡ.
          </p>
        </Reveal>
        <div className='grid auto-rows-[140px] grid-cols-2 gap-3 md:auto-rows-[210px] md:grid-cols-5'>
          {MOMENTS.map((m, i) => (
            <Reveal
              key={m.name}
              index={i % 5}
              direction='zoom'
              className={m.span}
            >
              <ContentCard
                size='sm'
                interactive
                title={m.name}
                layout='overlay'
                imageAlt={m.name}
                className='h-full min-h-0'
                image={`${IMG}/${m.img}.jpg`}
                eyebrow={
                  <span className='tnum font-bold text-[#FDE68A]'>
                    {m.time}
                  </span>
                }
              />
            </Reveal>
          ))}
        </div>
      </section>

      {/* How it works: interactive steps driving a trip-screen mock */}
      <HowItWorks />

      {/* Money */}
      <section className='container-app grid gap-10 pb-20 md:grid-cols-[1fr_1.4fr_1fr] md:items-center md:pb-28'>
        <Reveal className='space-y-4'>
          <H2>
            Chia tiền
            <br />
            rõ ràng.
          </H2>
          <p className='text-muted-foreground'>
            Ghi lại từng khoản chi, chia đều hoặc theo món, chụp hóa đơn để tự
            nhận số tiền. Cuối chuyến, HarmoTrek tính ai trả ai với ít lần
            chuyển khoản nhất và tạo sẵn mã QR. Tiền chuyển thẳng giữa tài khoản
            của các bạn, HarmoTrek không giữ tiền.
          </p>
        </Reveal>
        <Reveal index={1}>
          <dl className='tnum divide-y border-t-2 border-ink text-sm'>
            {[
              ['Tổng chi cả chuyến', '3.240.000đ', ''],
              ['Quỹ nhóm còn lại', '760.000đ', ''],
              ['Linh trả bạn', '+150.000đ', 'text-primary'],
              ['Bạn trả Minh Anh', '−230.000đ', 'text-kinetic-text'],
            ].map(([k, v, c]) => (
              <div key={k} className='flex justify-between py-3'>
                <dt className='text-muted-foreground'>{k}</dt>
                <dd className={cn('font-bold', c)}>{v}</dd>
              </div>
            ))}
            <p className='pt-3 text-xs text-muted-foreground'>
              9 khoản nợ, gộp lại còn{' '}
              <strong className='text-foreground'>3 lần chuyển khoản</strong>
            </p>
          </dl>
        </Reveal>
        <Reveal
          index={2}
          direction='right'
          className='rounded-lg border bg-card p-5'
        >
          <p className='text-xs text-muted-foreground'>Chuyển cho Minh Anh</p>
          <p className='tnum mb-3 text-2xl font-bold'>230.000đ</p>
          <div
            aria-hidden
            className='mx-auto grid size-36 grid-cols-7 gap-0.5 p-1'
          >
            {Array.from({ length: 49 }, (_, i) => (
              <span
                key={i}
                className={(i * 7 + (i >> 2)) % 3 ? 'bg-ink' : 'bg-transparent'}
              />
            ))}
          </div>
          <p className='mt-3 text-center text-xs text-muted-foreground'>
            Quét mã QR · nội dung chuyển khoản đã điền sẵn
          </p>
        </Reveal>
      </section>

      {/* Seasonal picks: what is in season this month */}
      <SeasonalPicks />

      {/* Reference trips */}
      <section
        id='tham-khao'
        className='container-app grid gap-8 py-20 md:grid-cols-[1fr_2.6fr]'
      >
        <Reveal className='space-y-3'>
          <H2 className='md:text-4xl'>
            Chuyến đi
            <br />
            tham khảo
          </H2>
          <p className='text-sm text-muted-foreground'>
            Lịch trình thật do các nhóm đã đi chia sẻ, bạn có thể dùng lại làm
            điểm bắt đầu. Chỉ hiển thị địa điểm và giờ giấc, không có thông tin
            thành viên.
          </p>
          <Link
            href={ROUTES.AUTH.SIGNUP}
            className='text-sm font-bold text-primary underline'
          >
            Xem tất cả
          </Link>
        </Reveal>
        <ul className='divide-y border-y'>
          {REFERENCE.map((r, i) => (
            <Reveal
              as='li'
              index={i}
              key={r.title}
              className='py-3'
              direction='right'
            >
              <ContentCard
                as='div'
                size='sm'
                surface='plain'
                title={r.title}
                subtitleLines={1}
                imageAlt={r.title}
                subtitle={r.route}
                layout='horizontal'
                href={ROUTES.AUTH.SIGNUP}
                image={`${IMG}/${r.img}.jpg`}
                aside={
                  <span className='hidden sm:block'>
                    {r.meta}
                    <br />
                    {r.cost}
                  </span>
                }
              />
            </Reveal>
          ))}
        </ul>
      </section>

      <footer className='bg-ink py-10 text-sm text-[#CBD5E1]'>
        <div className='container-app grid gap-8 md:grid-cols-[2fr_1fr_1fr_1fr]'>
          <div>
            <p className='mb-2 font-bold text-white'>HarmoTrek</p>
            <p className='max-w-xs'>
              Lên kế hoạch du lịch cùng nhóm: lịch trình hợp ý mọi người, đồng
              hành trong chuyến đi và chia tiền rõ ràng khi về.
            </p>
          </div>
          <div className='space-y-1.5'>
            <p className='font-semibold text-white'>Sản phẩm</p>
            <p>
              <Link href={ROUTES.AUTH.SIGNUP} className='hover:text-white'>
                Khám phá địa điểm
              </Link>
            </p>
            <p>
              <Link href={ROUTES.AUTH.SIGNUP} className='hover:text-white'>
                Chuyến đi
              </Link>
            </p>
            <p>
              <Link href={ROUTES.AUTH.SIGNUP} className='hover:text-white'>
                Sổ chi tiêu
              </Link>
            </p>
          </div>
          <div className='space-y-1.5'>
            <p className='font-semibold text-white'>Điểm đến</p>
            <p>
              <a href='#mua-nay' className='hover:text-white'>
                Gợi ý theo mùa
              </a>
            </p>
          </div>
          <div className='space-y-1.5'>
            <p className='font-semibold text-white'>Cộng đồng</p>
            <p>
              <a href='#tham-khao' className='hover:text-white'>
                Chuyến đi tham khảo
              </a>
            </p>
            <p>
              <Link href={ROUTES.AUTH.SIGNUP} className='hover:text-white'>
                Đề xuất địa điểm mới
              </Link>
            </p>
          </div>
        </div>
        <div className='container-app mt-10'>
          <div className='flex flex-col gap-3 border-t border-white/10 pt-6 text-xs text-[#94A3B8] sm:flex-row sm:items-center sm:justify-between'>
            <p>© {new Date().getFullYear()} HarmoTrek. All rights reserved.</p>
            <nav
              aria-label='Pháp lý'
              className='flex flex-wrap gap-x-5 gap-y-2'
            >
              <a
                href={ROUTES.LEGAL.TERMS}
                className='transition-colors hover:text-white hover:underline'
              >
                Điều khoản sử dụng
              </a>
              <a
                href={ROUTES.LEGAL.PRIVACY}
                className='transition-colors hover:text-white hover:underline'
              >
                Chính sách quyền riêng tư
              </a>
            </nav>
          </div>
        </div>
      </footer>
    </div>
  );
}
