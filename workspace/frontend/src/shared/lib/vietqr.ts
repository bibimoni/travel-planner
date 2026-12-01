/**
 * VietQR (NAPAS 247, EMVCo) payload for "transfer to account". Built locally
 * so a bank account number is never sent to an outside QR service.
 */

const tlv = (id: string, value: string) =>
  `${id}${String(value.length).padStart(2, '0')}${value}`;

/** CRC-16/CCITT-FALSE over the whole payload including the "6304" prefix. */
const crc16 = (data: string) => {
  let crc = 0xffff;
  for (let i = 0; i < data.length; i++) {
    crc ^= data.charCodeAt(i) << 8;
    for (let j = 0; j < 8; j++) {
      crc = crc & 0x8000 ? ((crc << 1) ^ 0x1021) & 0xffff : (crc << 1) & 0xffff;
    }
  }
  return crc.toString(16).toUpperCase().padStart(4, '0');
};

type VietQrInput = {
  /** Transfer note (≤ 25 chars is safest for bank apps). */
  note?: string;
  /** NAPAS BIN, e.g. "970436" for Vietcombank. */
  bankBin: string;
  /** VND. Omit for a sample code the payer types the amount into. */
  amount?: number;
  accountNumber: string;
};

export const buildVietQr = ({
  note,
  amount,
  bankBin,
  accountNumber,
}: VietQrInput) => {
  const account = tlv('00', bankBin) + tlv('01', accountNumber);
  const merchant =
    tlv('00', 'A000000727') + tlv('01', account) + tlv('02', 'QRIBFTTA');

  const body =
    tlv('00', '01') +
    // 11 = reusable QR, 12 = one-off QR with an amount.
    tlv('01', amount ? '12' : '11') +
    tlv('38', merchant) +
    tlv('53', '704') +
    (amount ? tlv('54', String(Math.round(amount))) : '') +
    tlv('58', 'VN') +
    (note ? tlv('62', tlv('08', note)) : '') +
    '6304';

  return body + crc16(body);
};
