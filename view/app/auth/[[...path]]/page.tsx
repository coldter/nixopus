'use client';

import { useZitadel } from '@zitadel/react';
import { LoginForm } from '@/components/features/login-form';

export default function Auth() {
  const { signIn } = useZitadel();

  return (
    <div className="flex min-h-svh flex-col items-center justify-center p-6 md:p-10">
      <div className="w-full max-w-sm md:max-w-3xl">
        <LoginForm
          handleLogin={signIn}
        />
      </div>
    </div>
  );
}
