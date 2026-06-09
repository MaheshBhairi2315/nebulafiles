import type { ReactNode } from 'react';

export const metadata = {
  title: 'NebulaFiles Admin',
  description: 'Distributed file-services administration dashboard',
};

export default function RootLayout({ children }: { children: ReactNode }) {
  return (
    <html lang="en">
      <body>{children}</body>
    </html>
  );
}
