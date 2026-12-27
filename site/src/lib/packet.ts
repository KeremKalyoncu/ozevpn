// One DNS query for discord.com and the same packet inside WireGuard. The bytes
// are real: lib.test.ts decrypts the second one and gets the first one back.
// Addresses other than the home network's are documentation addresses.
export const PLAIN =
  '450000393c1d4000401100a5c0a80114cb007135ca6c0035002560681a2b0100000100000000000007646973636f726403636f6d0000010001';
export const SEALED =
  '4500007c3c1e400040111262c0a80114c6336401ca6c09680068611b040000009ec0317d2900000000000000a1b37397d2427a8bb133bd3b01c2ea694075d7f2ae7c1833c7fa3b3ae6ccd868a36a33ebfcdf0a590c4af45b1a9cd4f24b619683e660b07795ac3d42e1039b891cdeb28d9c7921c822bde544ea936b86';

export const bytes = (hex: string): string[] => hex.match(/../g) ?? [];

/** The bytes of PLAIN that spell the site's name. */
export const inName = (index: number) => index >= 41 && index < 52;
