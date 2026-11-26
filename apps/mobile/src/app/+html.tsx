import { ScrollViewStyleReset, useServerDocumentContext } from 'expo-router/html';
import type { PropsWithChildren } from 'react';

const glassStyle = `
@supports (backdrop-filter: blur(1px)) or (-webkit-backdrop-filter: blur(1px)) {
  #parallel-glass-options, #parallel-glass-dock {
    background: linear-gradient(155deg, rgba(255,255,255,.94), rgba(239,248,236,.78));
    backdrop-filter: blur(24px) saturate(155%);
    -webkit-backdrop-filter: blur(24px) saturate(155%);
  }
}
@media (prefers-reduced-transparency: reduce), (prefers-contrast: more) {
  #parallel-glass-options, #parallel-glass-dock { background: #f3f9f1; backdrop-filter: none; -webkit-backdrop-filter: none; }
}
#parallel-glass-options button:focus-visible,
#parallel-glass-dock button:focus-visible,
#parallel-glass-dock [role="button"]:focus-visible { outline: 2px solid #153727; outline-offset: -3px; }
`;

export default function Root({ children }: PropsWithChildren) {
  const { htmlAttributes, bodyAttributes, headNodes, bodyNodes } = useServerDocumentContext();
  return (
    <html {...htmlAttributes} lang="ru">
      <head>
        <meta name="viewport" content="width=device-width, initial-scale=1" />
        {headNodes}
        <ScrollViewStyleReset />
        <style>{glassStyle}</style>
      </head>
      <body {...bodyAttributes}>
        {children}
        {bodyNodes}
      </body>
    </html>
  );
}
