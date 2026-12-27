import { Reveal } from './Reveal';

type Props = { id: string; title: string; lead?: string };

/** Monumental title at the left edge, the lead set off to the right under it. */
export function SectionHead({ id, title, lead }: Props) {
  return (
    <div className="wrap swiss gap-y-6">
      <Reveal id={id} className="display md:col-span-12 md:-ml-[0.05em]">{title}</Reveal>
      {lead && <p className="lead md:col-span-5 md:col-start-7 md:mt-8">{lead}</p>}
    </div>
  );
}
