import { renderToString } from 'react-dom/server';
import { App } from './App';
import { copy } from './lib/copy';

export const render = () => renderToString(<App />);

export const faqSchema = () => ({
  '@context': 'https://schema.org',
  '@type': 'FAQPage',
  mainEntity: copy.tr.faq.items.map((item) => ({
    '@type': 'Question',
    name: item.title,
    acceptedAnswer: { '@type': 'Answer', text: item.text },
  })),
});
