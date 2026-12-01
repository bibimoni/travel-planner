import type { Metadata } from 'next';

import { MapPinIcon, ArrowRightIcon, CalendarDaysIcon } from 'lucide-react';

import { Logo } from '@/shared/components/Logo';
import { Badge } from '@/shared/components/ui/badge';
import { Button } from '@/shared/components/ui/button';
import { ContentCard } from '@/shared/components/ContentCard';

export const metadata: Metadata = {
  title: 'Design system',
  robots: { index: false, follow: false },
};

const IMG = '/images/places';

function Section({
  id,
  title,
  children,
  description,
}: {
  id: string;
  title: string;
  description?: string;
  children: React.ReactNode;
}) {
  return (
    <section id={id} className='scroll-mt-6 space-y-5 border-t py-10'>
      <div>
        <h2 className='text-2xl font-bold tracking-[-0.02em]'>{title}</h2>
        {description && (
          <p className='mt-1 max-w-2xl text-muted-foreground'>{description}</p>
        )}
      </div>
      {children}
    </section>
  );
}

function Label({ children }: { children: React.ReactNode }) {
  return (
    <p className='mb-2 font-mono text-xs text-subtle-foreground'>{children}</p>
  );
}

/**
 * Living reference of the shared components. Not linked from the app;
 * open /design-system during development or design review.
 */
export default function DesignSystemPage() {
  return (
    <div className='container-app py-10'>
      <header className='mb-6 flex flex-wrap items-center justify-between gap-4'>
        <Logo />
        <nav className='flex flex-wrap gap-4 text-sm font-semibold text-primary'>
          <a href='#buttons'>Button</a>
          <a href='#badges'>Badge</a>
          <a href='#card-vertical'>Card dọc</a>
          <a href='#card-horizontal'>Card ngang</a>
          <a href='#card-overlay'>Card ảnh nền</a>
          <a href='#card-states'>Trạng thái</a>
        </nav>
      </header>
      <h1 className='text-4xl font-bold tracking-[-0.03em]'>
        HarmoTrek design system
      </h1>
      <p className='mt-2 mb-4 max-w-2xl text-muted-foreground'>
        Component dùng chung, theo token trong{' '}
        <code>workspace/UI design/DESIGN.md</code>. Mã nguồn ở{' '}
        <code>src/shared/components</code>.
      </p>

      <Section
        id='buttons'
        title='Button'
        description='Một nút kinetic (cam) mỗi màn cho hành động chính nhất; default (xanh) cho phần lớn hành động.'
      >
        <div className='flex flex-wrap items-center gap-3'>
          {(
            [
              'default',
              'kinetic',
              'outline',
              'secondary',
              'tint',
              'ghost',
              'link',
              'destructive',
            ] as const
          ).map(v => (
            <Button key={v} variant={v}>
              {v}
            </Button>
          ))}
        </div>
        <div className='flex flex-wrap items-center gap-3'>
          {(['xs', 'sm', 'default', 'lg', 'xl'] as const).map(s => (
            <Button key={s} size={s}>
              size {s}
            </Button>
          ))}
        </div>
      </Section>

      <Section
        id='badges'
        title='Badge'
        description='kinetic: đang vào mùa / gấp. warning: trưởng nhóm, ngân sách, đang chờ. private: chỉ cho nội dung "Chỉ mình bạn thấy".'
      >
        <div className='flex flex-wrap items-center gap-2'>
          {(
            [
              'default',
              'kinetic',
              'kinetic-tint',
              'tint',
              'secondary',
              'outline',
              'warning',
              'success',
              'private',
              'danger',
            ] as const
          ).map(v => (
            <Badge key={v} variant={v}>
              {v}
            </Badge>
          ))}
          <span className='rounded-md bg-ink p-2'>
            <Badge variant='overlay'>overlay</Badge>
          </span>
        </div>
        <div className='flex flex-wrap items-center gap-2'>
          {(['sm', 'md', 'lg'] as const).map(s => (
            <Badge key={s} size={s} variant='kinetic'>
              size {s}
            </Badge>
          ))}
        </div>
      </Section>

      <Section
        id='card-vertical'
        title='ContentCard · dọc (vertical)'
        description='Ảnh trên, chữ dưới. surface="outline" là thẻ trắng có viền; surface="plain" không có khung, dùng cho phần giới thiệu.'
      >
        <div className='grid gap-6 sm:grid-cols-2 lg:grid-cols-4'>
          {(['sm', 'md', 'lg'] as const).map(size => (
            <div key={size}>
              <Label>size=&apos;{size}&apos;</Label>
              <ContentCard
                size={size}
                eyebrow='1 ngày'
                href='#card-vertical'
                image={`${IMG}/cau-the-huc.jpg`}
                title='Một ngày tham quan quanh Hồ Gươm'
                subtitle='Đền Ngọc Sơn → Tháp Rùa → Nhà hát Lớn'
                badge={<Badge variant='overlay'>Tham khảo</Badge>}
                note={
                  <>
                    <MapPinIcon /> 6 điểm · ~350.000đ/người
                  </>
                }
              />
            </div>
          ))}
          <div>
            <Label>surface=&apos;plain&apos; aspect=&apos;portrait&apos;</Label>
            <ContentCard
              surface='plain'
              aspect='portrait'
              title='Nhà hát Lớn'
              image={`${IMG}/nha-hat-lon.jpg`}
              subtitle='Tràng Tiền · cách Hồ Gươm 900 m'
            />
          </div>
        </div>
        <div className='grid gap-6 rounded-lg bg-ink p-6 sm:grid-cols-3'>
          <div className='sm:col-span-3'>
            <Label>tone=&apos;inverse&apos; (trên nền tối)</Label>
          </div>
          {[
            ['bun-cha', 'Bún chả', 'Bữa trưa · Hàng Mành · ~60.000đ'],
            ['pho', 'Phở bò', 'Bữa sáng · Bát Đàn · ~70.000đ'],
            ['ca-phe-trung', 'Cà phê trứng', 'Buổi chiều · ~40.000đ'],
          ].map(([img, t, s]) => (
            <ContentCard
              key={t}
              title={t}
              subtitle={s}
              tone='inverse'
              surface='plain'
              image={`${IMG}/${img}.jpg`}
            />
          ))}
        </div>
      </Section>

      <Section
        id='card-horizontal'
        title='ContentCard · ngang (horizontal)'
        description='Ảnh nhỏ bên trái. Dùng cho danh sách, gợi ý "Sắp vào mùa", lời mời. aside đặt thông tin phụ bên phải.'
      >
        <div className='grid gap-4 lg:grid-cols-3'>
          {(['sm', 'md', 'lg'] as const).map(size => (
            <div key={size}>
              <Label>size=&apos;{size}&apos;</Label>
              <ContentCard
                size={size}
                title='Sa Pa'
                layout='horizontal'
                image={`${IMG}/sa-pa.jpg`}
                eyebrow='Vào mùa từ tháng sau · Tháng 12 – 1'
                subtitle='Săn mây trên đỉnh Fansipan, trời lạnh trong veo'
              />
            </div>
          ))}
        </div>
        <div>
          <Label>
            surface=&apos;plain&apos; + aside + href (cả thẻ bấm được)
          </Label>
          <ul className='divide-y border-y'>
            {[
              [
                'pho-duong-tau',
                '2 ngày phố cổ và ăn đêm',
                '2 ngày · 11 điểm',
                '~1,2 triệu/người',
              ],
              [
                'ca-phe-trung',
                'Cà phê và phố sách, đi thong thả',
                '1 ngày · 5 điểm',
                '~300.000đ/người',
              ],
            ].map(([img, t, a, b]) => (
              <ContentCard
                key={t}
                as='li'
                size='sm'
                title={t}
                surface='plain'
                className='py-3'
                layout='horizontal'
                href='#card-horizontal'
                image={`${IMG}/${img}.jpg`}
                subtitle='Hàng Mành → Đền Ngọc Sơn → Phố đi bộ'
                aside={
                  <>
                    <p>{a}</p>
                    <p>{b}</p>
                  </>
                }
              />
            ))}
          </ul>
        </div>
      </Section>

      <Section
        id='card-overlay'
        title='ContentCard · ảnh nền (overlay)'
        description='Chữ trắng trên ảnh, có lớp phủ navy. Dùng cho thẻ nổi bật và lưới ảnh.'
      >
        <div className='grid gap-4 md:grid-cols-2'>
          <div>
            <Label>size=&apos;lg&apos; + badge + note + actions</Label>
            <ContentCard
              size='lg'
              title='Hạ Long'
              layout='overlay'
              eyebrow='Quảng Ninh'
              image={`${IMG}/ha-long.jpg`}
              subtitle='Trời trong, ít mưa, ngắm vịnh rõ nhất trong năm'
              note={
                <>
                  <CalendarDaysIcon /> Tháng 10 – 11
                </>
              }
              badge={
                <Badge size='lg' variant='kinetic'>
                  Đang vào mùa
                </Badge>
              }
              actions={
                <Button size='sm' variant='outline' className='border-white'>
                  Lên kế hoạch <ArrowRightIcon />
                </Button>
              }
            />
          </div>
          <div className='grid gap-4'>
            <div>
              <Label>size=&apos;md&apos;</Label>
              <ContentCard
                title='Đà Lạt'
                layout='overlay'
                eyebrow='Lâm Đồng'
                image={`${IMG}/da-lat.jpg`}
                subtitle='Mùa dã quỳ vàng rực và đồi cỏ hồng'
              />
            </div>
            <div className='grid grid-cols-2 gap-4'>
              <div>
                <Label>size=&apos;sm&apos;</Label>
                <ContentCard
                  size='sm'
                  layout='overlay'
                  title='Tháp Rùa về đêm'
                  image={`${IMG}/thap-rua-dem.jpg`}
                  eyebrow={<span className='tnum text-[#FDE68A]'>22:00</span>}
                />
              </div>
              <div>
                <Label>sm, không ảnh</Label>
                <ContentCard
                  size='sm'
                  layout='overlay'
                  title='Chưa có ảnh'
                  eyebrow='placeholder'
                />
              </div>
            </div>
          </div>
        </div>
      </Section>

      <Section
        id='card-states'
        title='Trạng thái'
        description='Không truyền image: hiện ô giữ chỗ. loading: khung xương cùng kích thước. media={false}: thẻ chỉ có chữ.'
      >
        <div className='grid gap-6 sm:grid-cols-2 lg:grid-cols-4'>
          <div>
            <Label>không có image</Label>
            <ContentCard
              title='Phố sách Đinh Lễ'
              subtitle='Chưa có ảnh cho địa điểm này'
              badge={<Badge variant='warning'>Đang chờ duyệt</Badge>}
            />
          </div>
          <div>
            <Label>loading</Label>
            <ContentCard loading title='' />
          </div>
          <div>
            <Label>layout=&apos;horizontal&apos; loading</Label>
            <ContentCard loading title='' layout='horizontal' />
          </div>
          <div>
            <Label>media={'{false}'}</Label>
            <ContentCard
              media={false}
              title='Ngân sách tối đa'
              subtitle='≤ 800.000đ/ngày'
              badge={<Badge variant='private'>Chỉ mình bạn thấy</Badge>}
              actions={
                <Button size='sm' variant='outline'>
                  Sửa
                </Button>
              }
            />
          </div>
        </div>
      </Section>
    </div>
  );
}
