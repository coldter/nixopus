'use client';

import { ZITADEL, ZitadelConfig, ZitadelProvider } from '@zitadel/react';
import { useRouter } from 'next/navigation';

const zitadelConfig: ZitadelConfig = {
  authority: process.env.NEXT_PUBLIC_ZITADEL_AUTHORITY,
  client_id: process.env.NEXT_PUBLIC_ZITADEL_CLIENT_ID,
  project_id: process.env.NEXT_PUBLIC_ZITADEL_PROJECT_ID,
  redirect_uri: process.env.NEXT_PUBLIC_ZITADEL_REDIRECT_URI,
  scopes: 'openid profile email',
  environment: 'PROD',
};

export default function ({ children }: { children: React.ReactNode }) {
  const router = useRouter();

  const handleRedirect = (path: string) => {
    router.push(path);
  };

  return (
    <ZitadelProvider config={zitadelConfig} onRedirect={handleRedirect}>
      {children}
    </ZitadelProvider>
  );
}
