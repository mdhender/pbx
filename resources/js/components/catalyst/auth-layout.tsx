import type React from 'react';

export function AuthLayout({ children }: { children: React.ReactNode }) {
    return (
        <main className="relative flex min-h-dvh flex-col overflow-hidden bg-zinc-100 p-4 sm:p-6 lg:p-10 dark:bg-zinc-950">
            <img
                src="/images/landing-bg.webp"
                alt=""
                aria-hidden="true"
                fetchPriority="high"
                decoding="async"
                className="pointer-events-none absolute inset-0 size-full object-cover object-[72%_center] opacity-35 saturate-50 dark:opacity-25"
            />
            <div
                aria-hidden="true"
                className="pointer-events-none absolute inset-0 bg-linear-to-r from-zinc-100/80 via-zinc-100/45 to-zinc-100/15 dark:from-zinc-950/85 dark:via-zinc-950/50 dark:to-zinc-950/20"
            />
            <div className="relative z-10 flex grow items-center justify-center lg:justify-start lg:pl-12 xl:pl-24">
                <div className="flex w-full max-w-md justify-center rounded-2xl bg-white/90 p-8 shadow-lg ring-1 ring-zinc-950/10 backdrop-blur-md sm:p-10 dark:bg-zinc-900/85 dark:ring-white/10">
                    {children}
                </div>
            </div>
        </main>
    );
}
