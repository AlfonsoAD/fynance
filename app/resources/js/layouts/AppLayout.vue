<script setup lang="ts">
import { Head, Link, usePage } from '@inertiajs/vue3';
import { computed, onMounted } from 'vue';
import FynanceLogo from '@/components/FynanceLogo.vue';
import NavIcon, { type NavSection } from '@/components/NavIcon.vue';
import { colorValue } from '@/lib/colors';
import { useOnline } from '@/lib/device';
import { syncDevice } from '@/lib/push';
import type { SharedProps, Workspace } from '@/types';

const props = defineProps<{
    title: string;
    workspace?: Workspace | null;
    section?: NavSection;
    back?: string;
    compact?: boolean;
    focused?: boolean;
    spentPercent?: number | null;
}>();

const page = usePage<SharedProps>();
const online = useOnline();
const user = computed(() => page.props.user);
onMounted(() => {
    if (user.value) syncDevice(user.value.id).catch(() => undefined);
});
const active = computed(() => props.workspace?.kind ?? 'family');
const personal = computed(() => page.props.workspaces?.find((w) => w.kind === 'personal'));
const family = computed(() => page.props.workspaces?.find((w) => w.kind === 'family'));
const personalColor = computed(() => colorValue(user.value?.personalColor, 'corn'));
const familyColor = computed(() => colorValue(user.value?.familyColor, 'sky'));
const toast = computed(() => (typeof page.flash.toast === 'string' ? page.flash.toast : null));
const recorded = computed(() => {
    const value = page.flash.recorded as { id: string; action: keyof typeof recordedText } | undefined;
    return value && { text: recordedText[value.action], id: value.id };
});
const recordedText = {
    recorded: 'Listo, se registró.',
    corrected: 'Listo, se corrigió.',
    canceled: 'Se anuló. Ya no cuenta en tus saldos.',
};
const base = computed(() => `/w/${(props.workspace ?? personal.value)?.id}`);

// Home already has its own button, and focused screens keep one task at a time.
const canRecord = computed(() => !!props.workspace && props.section !== 'home' && !props.focused);

const tabs = computed(() => [
    { kind: 'personal', label: 'Personal', href: `/w/${personal.value?.id}` },
    { kind: 'family', label: 'Familia', href: family.value ? `/w/${family.value.id}` : '/household/create' },
]);
const sections = computed<{ key: NavSection; label: string; href: string }[]>(() => [
    { key: 'home', label: 'Inicio', href: base.value },
    ...(props.workspace?.kind === 'family'
        ? [{ key: 'chores' as const, label: 'Quehaceres', href: `${base.value}/chores` }]
        : []),
    { key: 'history', label: 'Historial', href: `${base.value}/history` },
    { key: 'plan', label: 'Plan', href: `${base.value}/plan` },
    { key: 'more', label: 'Más', href: `${base.value}/more` },
]);
</script>

<template>
    <Head :title="title" />
    <div
        class="flex min-h-dvh flex-col"
        :style="{
            '--space': active === 'family' ? familyColor : personalColor,
            '--personal': personalColor,
            '--family': familyColor,
        }"
    >
        <header class="pt-3.5 md:pt-5">
            <div class="container-page mb-2.5 flex items-center justify-between gap-4">
                <Link :href="base" class="flex min-h-11 items-center">
                    <FynanceLogo :percent="spentPercent" class="h-7 w-auto md:h-8" />
                </Link>
                <div class="flex items-center gap-5">
                    <Link
                        v-if="canRecord"
                        :href="`${base}/movements/create`"
                        :aria-label="`Registrar gasto${active === 'family' ? ' del hogar' : ''}`"
                        class="fixed right-4 bottom-[calc(80px+env(safe-area-inset-bottom))] z-10 flex min-h-13 items-center gap-1.5 rounded-full bg-ink px-5 font-extrabold text-paper shadow-lg hover:bg-ink/85 md:static md:min-h-11 md:shadow-none"
                    >
                        <span aria-hidden="true" class="text-2xl leading-none">+</span>Gasto
                    </Link>
                    <Link
                        v-if="user"
                        href="/profile"
                        :aria-label="`${user.name}, tu perfil y colores`"
                        class="flex min-h-11 items-center gap-2.5 font-semibold"
                    >
                        <span
                            aria-hidden="true"
                            class="avatar grid size-[38px] place-items-center rounded-full font-extrabold text-onspace shadow-[0_0_0_2px_var(--color-ink)]"
                            >{{ user.name.charAt(0).toUpperCase() }}</span
                        >
                        <span class="hidden lg:inline">{{ user.name }}</span>
                    </Link>
                </div>
            </div>
            <div class="container-page flex items-end gap-1.5">
                <div role="group" aria-label="Espacio" class="flex gap-1.5">
                    <Link
                        v-for="tab in tabs"
                        :key="tab.kind"
                        :href="tab.href"
                        :aria-current="tab.kind === active ? 'true' : undefined"
                        class="flex min-h-12 items-center rounded-t-lg px-[22px] font-semibold md:min-h-[54px] md:px-[30px]"
                        :class="tab.kind === active ? 'bg-hero font-extrabold' : 'bg-wash text-muted'"
                    >
                        {{ tab.label }}
                    </Link>
                </div>
                <nav
                    aria-label="Secciones"
                    :class="{ 'max-md:hidden': focused }"
                    class="fixed inset-x-0 bottom-0 z-10 flex border-t border-line bg-paper px-1 pb-[env(safe-area-inset-bottom)] md:static md:ml-auto md:gap-7 md:border-0 md:p-0"
                >
                    <Link
                        v-for="item in sections"
                        :key="item.key"
                        :href="item.href"
                        :aria-current="item.key === section ? 'page' : undefined"
                        class="group flex min-h-[66px] min-w-0 flex-1 flex-col items-center justify-center gap-1 text-[12px] leading-none max-[359px]:text-[11px] font-semibold tracking-tight text-muted hover:text-ink aria-[current]:font-extrabold aria-[current]:text-ink md:min-h-[54px] md:flex-none md:border-b-4 md:border-transparent md:text-[17px] md:tracking-normal md:aria-[current]:border-ink"
                    >
                        <span
                            class="grid h-8 w-14 place-items-center rounded-full group-aria-[current]:bg-space group-aria-[current]:text-onspace md:hidden"
                        >
                            <NavIcon :name="item.key" class="size-6" />
                        </span>
                        {{ item.label }}
                    </Link>
                </nav>
            </div>
        </header>
        <div class="bg-hero">
            <div class="container-page pt-5 pb-6 md:pt-8 md:pb-7">
                <Link v-if="back" :href="back" class="link min-h-11">Volver</Link>
                <h1
                    :class="
                        compact
                            ? 'font-semibold'
                            : 'text-[30px] leading-[1.1] font-extrabold tracking-tight md:text-[40px]'
                    "
                    tabindex="-1"
                >
                    {{ title }}
                </h1>
                <slot name="hero" />
            </div>
        </div>
        <div role="status">
            <p v-if="!online" class="border-b-2 border-ink py-3 font-semibold">
                <span class="container-page block">Sin conexión. Lo que ves puede no estar al día.</span>
            </p>
            <p v-if="toast" class="bg-ink py-3.5 text-paper"><span class="container-page block">{{ toast }}</span></p>
            <div v-if="recorded" class="bg-ink text-paper">
                <p class="container-page flex min-h-[54px] items-center justify-between gap-4">
                    {{ recorded.text }}
                    <Link
                        v-if="section === 'home'"
                        :href="`${base}/movements/${recorded.id}`"
                        class="link focus-visible:outline-paper"
                        >Ver o corregir</Link
                    >
                </p>
            </div>
        </div>
        <main
            class="container-page flex-1 md:pb-18"
            :class="
                canRecord
                    ? 'pb-[calc(150px+env(safe-area-inset-bottom))]'
                    : 'pb-[calc(100px+env(safe-area-inset-bottom))]'
            "
        >
            <slot />
        </main>
    </div>
</template>
