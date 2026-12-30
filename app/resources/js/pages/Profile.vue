<script setup lang="ts">
import { Link, router, useForm, usePage } from '@inertiajs/vue3';
import { computed, ref, watch } from 'vue';
import ChoiceGroup from '@/components/ChoiceGroup.vue';
import TextField from '@/components/TextField.vue';
import AppLayout from '@/layouts/AppLayout.vue';
import { palette } from '@/lib/colors';
import { signOut } from '@/lib/push';
import { savedTheme, saveTheme, themes } from '@/lib/theme';
import type { SharedProps, SpaceKind, Workspace } from '@/types';

defineProps<{ workspace: Workspace; twoFactor: boolean }>();
const page = usePage<SharedProps>();
const failed = ref(false);
const theme = ref(savedTheme());
watch(theme, saveTheme);
const chosen = computed(() => ({ personal: page.props.user?.personalColor, family: page.props.user?.familyColor }));
const groups: { kind: SpaceKind; other: SpaceKind; label: string }[] = [
    { kind: 'personal', other: 'family', label: 'Color de Personal' },
    { kind: 'family', other: 'personal', label: 'Color de Familia' },
];

const password = useForm({ current: '', password: '' });
const changePassword = () =>
    password.put('/profile/password', { preserveScroll: true, onSuccess: () => password.reset() });

function choose(kind: SpaceKind, color: string) {
    failed.value = false;
    router.put(
        '/profile/colors',
        { ...chosen.value, [kind]: color },
        { preserveScroll: true, preserveState: true, onError: () => (failed.value = true) },
    );
}
</script>

<template>
    <AppLayout title="Tu perfil" :workspace="workspace" section="more" :back="`/w/${workspace.id}/more`">
        <section class="max-w-[560px] pt-6">
            <ChoiceGroup v-model="theme" label="Apariencia" :options="themes" />
            <p class="mt-2 text-[15px] text-muted">
                Automático usa el modo de tu equipo. Se guarda solo en este equipo.
            </p>
        </section>
        <p class="pt-8">Estos colores son solo tuyos. Cada quien ve la app con los que eligió.</p>
        <div class="columns">
            <fieldset v-for="group in groups" :key="group.kind" class="mt-7">
                <legend class="font-extrabold">{{ group.label }}</legend>
                <div class="mt-3.5 grid grid-cols-4 gap-2.5">
                    <label
                        v-for="(color, key) in palette"
                        :key="key"
                        class="relative grid min-h-[84px] cursor-pointer content-start justify-items-center gap-1.5 text-[15px] has-checked:font-extrabold has-disabled:cursor-not-allowed has-disabled:text-muted"
                    >
                        <input
                            type="radio"
                            :name="group.kind"
                            :value="key"
                            :checked="chosen[group.kind] === key"
                            :disabled="chosen[group.other] === key"
                            class="peer absolute inset-0 cursor-pointer opacity-0"
                            @change="choose(group.kind, key)"
                        />
                        <span
                            class="h-13 w-full rounded-md peer-checked:shadow-[0_0_0_2px_var(--color-paper),0_0_0_5px_var(--color-ink)] peer-focus-visible:outline-3 peer-focus-visible:outline-offset-[7px] peer-focus-visible:outline-ink peer-disabled:opacity-35"
                            :style="{ background: color.value }"
                        />
                        {{ color.label }}
                    </label>
                </div>
            </fieldset>
        </div>
        <p v-if="failed" role="alert" class="mt-4 font-semibold text-out">No se guardó el color. Inténtalo de nuevo.</p>
        <p class="mt-4 text-[15px] text-muted">
            No puedes usar el mismo color en los dos espacios, para que siempre los distingas.
        </p>
        <section class="mt-10 max-w-[420px]">
            <h2 class="section-title">Verificación en dos pasos</h2>
            <p class="mt-2">
                {{ twoFactor ? 'Está activa.' : 'Protege tu cuenta con un código de tu teléfono al entrar.' }}
            </p>
            <Link href="/profile/two-factor" class="link">{{ twoFactor ? 'Administrar' : 'Activar' }}</Link>
        </section>
        <form class="mt-10 grid max-w-[420px] gap-5" @submit.prevent="changePassword">
            <h2 class="section-title">Cambiar contraseña</h2>
            <TextField
                v-model="password.current"
                label="Contraseña actual"
                type="password"
                autocomplete="current-password"
                required
                :error="password.errors.current"
            />
            <TextField
                v-model="password.password"
                label="Contraseña nueva"
                type="password"
                autocomplete="new-password"
                minlength="10"
                required
                hint="Al menos 10 caracteres."
                :error="password.errors.password"
            />
            <button class="btn-secondary" :disabled="password.processing">
                {{ password.processing ? 'Guardando…' : 'Cambiar contraseña' }}
            </button>
        </form>
        <button type="button" class="link mt-6" @click="signOut">Salir</button>
    </AppLayout>
</template>
