import { Reveal } from './Reveal';

type Props = { index: string; label: string; id: string; title: string; lead?: string };

/** Narrow technical column on the left, monumental type on the right. */
export function SectionHead({ index, label, id, title, lead }: Props) {
  return (
    <div className="wrap swiss gap-y-6">
      <p className="meta md:col-span-3 md:pt-[1.6vw]">{index} / {label}</p>
      <Reveal id={id} className="display md:col-span-9 md:-ml-[0.05em]">{title}</Reveal>
      {lead && <p className="lead md:col-span-5 md:col-start-7 md:mt-8">{lead}</p>}
    </div>
  );
}
