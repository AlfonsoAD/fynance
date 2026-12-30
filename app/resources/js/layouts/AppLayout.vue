<script setup lang="ts">
import { Head, Link, usePage } from '@inertiajs/vue3';
import { computed, onMounted } from 'vue';
import { colorValue } from '@/lib/colors';
import { useOnline } from '@/lib/device';
import { syncDevice } from '@/lib/push';
import type { SharedProps, Workspace } from '@/types';

const props = defineProps<{
    title: string;
    workspace?: Workspace | null;
    section?: 'home' | 'chores' | 'history' | 'plan' | 'more';
    back?: string;
    compact?: boolean;
    focused?: boolean;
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

const tabs = computed(() => [
    { kind: 'personal', label: 'Personal', href: `/w/${personal.value?.id}` },
    { kind: 'family', label: 'Familia', href: family.value ? `/w/${family.value.id}` : '/household/create' },
]);
const sections = computed(() => [
    { key: 'home', label: 'Inicio', href: base.value },
    ...(props.workspace?.kind === 'family'
        ? [{ key: 'chores', label: 'Quehaceres', href: `${base.value}/chores` }]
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
            <div class="container-page flex items-end gap-1.5">
                <div role="group" aria-label="Espacio" class="flex gap-1.5">
                    <Link
                        v-for="tab in tabs"
                        :key="tab.kind"
                        :href="tab.href"
                        :aria-current="tab.kind === active ? 'true' : undefined"
                        class="flex min-h-12 items-center rounded-t-lg px-[22px] font-semibold md:min-h-[54px] md:px-[30px]"
                        :class="tab.kind === active ? 'bg-space font-extrabold' : 'bg-wash text-muted'"
                    >
                        {{ tab.label }}
                    </Link>
                </div>
                <nav
                    aria-label="Secciones"
                    :class="{ 'max-md:hidden': focused }"
                    class="fixed inset-x-0 bottom-0 z-10 flex border-t border-line bg-white pb-[env(safe-area-inset-bottom)] md:static md:ml-auto md:flex md:gap-7 md:border-0 md:pb-0"
                >
                    <Link
                        v-for="item in sections"
                        :key="item.key"
                        :href="item.href"
                        :aria-current="item.key === section ? 'page' : undefined"
                        class="-mt-px flex min-h-[58px] flex-auto items-center justify-center border-t-4 border-transparent font-semibold text-muted hover:text-ink aria-[current]:border-ink aria-[current]:font-extrabold aria-[current]:text-ink md:mt-0 md:min-h-[54px] md:border-t-0 md:border-b-4"
                    >
                        {{ item.label }}
                    </Link>
                </nav>
                <Link
                    v-if="user"
                    href="/profile"
                    :aria-label="`${user.name}, tu perfil y colores`"
                    class="mb-1.5 ml-auto flex min-h-11 items-center gap-2.5 self-center font-semibold md:ml-5"
                >
                    <span
                        aria-hidden="true"
                        class="grid size-[38px] place-items-center rounded-full font-extrabold shadow-[0_0_0_2px_var(--color-ink)]"
                        style="background: linear-gradient(90deg, var(--personal) 50%, var(--family) 50%)"
                        >{{ user.name.charAt(0).toUpperCase() }}</span
                    >
                    <span class="hidden lg:inline">{{ user.name }}</span>
                </Link>
            </div>
        </header>
        <div class="bg-space">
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
            <p v-if="toast" class="bg-ink py-3.5 text-white"><span class="container-page block">{{ toast }}</span></p>
            <div v-if="recorded" class="bg-ink text-white">
                <p class="container-page flex min-h-[54px] items-center justify-between gap-4">
                    {{ recorded.text }}
                    <Link
                        v-if="section === 'home'"
                        :href="`${base}/movements/${recorded.id}`"
                        class="link focus-visible:outline-white"
                        >Ver o corregir</Link
                    >
                </p>
            </div>
        </div>
        <main class="container-page flex-1 pb-[calc(100px+env(safe-area-inset-bottom))] md:pb-18">
            <slot />
        </main>
    </div>
</template>
