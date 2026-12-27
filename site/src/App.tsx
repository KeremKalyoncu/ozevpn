import { CurtainRevealFooter } from './components/CurtainRevealFooter';
import { Faq } from './components/Faq';
import { GlobalNetworkGlobe } from './components/GlobalNetworkGlobe';
import { HeroTunnel } from './components/HeroTunnel';
import { PinnedEncryptionStory } from './components/PinnedEncryptionStory';
import { SecurityBentoAndPricing } from './components/SecurityBentoAndPricing';
import { SmartNavbar } from './components/SmartNavbar';
import { SmoothScrollProvider } from './components/SmoothScrollProvider';
import { SiteProvider, useSite } from './lib/site';

function Page() {
  const { t } = useSite();
  return (
    <>
      <a href="#main" className="fixed top-3 left-3 z-50 -translate-y-24 rounded-full bg-signal px-5 py-3 font-medium text-on-signal focus:translate-y-0">{t.skip}</a>
      <SmartNavbar />
      <div className="relative">
        <main id="main" className="relative z-10 bg-canvas shadow-[0_40px_80px_rgb(0_0_0/0.7)]">
          <div className="atmosphere" />
          <div className="relative">
            <HeroTunnel />
            <PinnedEncryptionStory />
            <GlobalNetworkGlobe />
            <SecurityBentoAndPricing />
            <Faq />
          </div>
        </main>
        <CurtainRevealFooter />
      </div>
    </>
  );
}

export function App() {
  return (
    <SiteProvider>
      <SmoothScrollProvider>
        <Page />
      </SmoothScrollProvider>
    </SiteProvider>
  );
}
