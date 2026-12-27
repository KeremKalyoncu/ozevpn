import { LATEST } from '../lib/release';
import { useSite } from '../lib/site';
import { Cipher } from './Cipher';

type Props = { platform: 'windows' | 'android'; label: string; primary?: boolean; className?: string };

export function DownloadLink({ platform, label, primary = false, className = '' }: Props) {
  const { release } = useSite();
  const href = release && release !== 'failed' ? release[platform] : LATEST;
  const look = primary
    ? 'bg-signal text-on-signal hover:bg-ink hover:text-canvas'
    : 'border border-line-strong text-ink hover:border-signal hover:text-signal';
  return (
    <a href={href} className={`inline-flex min-h-14 items-center justify-between px-6 font-medium transition-colors ${look} ${className}`}>
      <Cipher>{label}</Cipher>
    </a>
  );
}
