import { CurtainRevealFooter } from './components/CurtainRevealFooter';
import { Faq } from './components/Faq';
import { GlobalNetworkGlobe } from './components/GlobalNetworkGlobe';
import { HeroTunnel } from './components/HeroTunnel';
import { PacketInspector } from './components/PacketInspector';
import { PinnedEncryptionStory } from './components/PinnedEncryptionStory';
import { LogsAndPricing } from './components/LogsAndPricing';
import { Maker } from './components/Maker';
import { Measurements } from './components/Measurements';
import { SmartNavbar } from './components/SmartNavbar';
import { SmoothScrollProvider } from './components/SmoothScrollProvider';
import { SiteProvider, useSite } from './lib/site';
import type { Lang } from './lib/copy';

function Page() {
  const { t } = useSite();
  return (
    <>
      <a href="#main" className="fixed top-3 left-3 z-50 -translate-y-24 bg-signal px-5 py-3 font-medium text-on-signal focus:translate-y-0">{t.skip}</a>
      <SmartNavbar />
      <div className="relative">
        <main id="main" className="relative z-10 bg-canvas">
          <div aria-hidden="true" className="blueprint"><div className="wrap swiss h-full max-md:hidden"><i /><i /><i /><i /></div></div>
          <div className="relative">
            <HeroTunnel />
            <PinnedEncryptionStory />
            <PacketInspector />
            <GlobalNetworkGlobe />
            <Measurements />
            <LogsAndPricing />
            <Maker />
            <Faq />
          </div>
        </main>
        <CurtainRevealFooter />
      </div>
      <div aria-hidden="true" className="grain" />
    </>
  );
}

export function App({ initialLang }: { initialLang?: Lang } = {}) {
  return (
    <SiteProvider initialLang={initialLang}>
      <SmoothScrollProvider>
        <Page />
      </SmoothScrollProvider>
    </SiteProvider>
  );
}
