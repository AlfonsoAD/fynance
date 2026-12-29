<script setup lang="ts">
import { Link, useForm } from '@inertiajs/vue3';
import { computed, ref } from 'vue';
import ConfirmDialog from '@/components/ConfirmDialog.vue';
import TextField from '@/components/TextField.vue';
import AppLayout from '@/layouts/AppLayout.vue';
import type { Workspace } from '@/types';

const props = defineProps<{
    workspace: Workspace;
    state: { enabled: boolean; codesLeft: number };
    setup: { key: string; link: string; qr: { size: number; path: string } } | null;
    codes: string[] | null;
}>();

const url = '/profile/two-factor';
const start = useForm({});
const confirm = useForm({ code: '', current: '' });
const manage = useForm({ current: '' });
const dialog = ref<InstanceType<typeof ConfirmDialog>>();
const copied = ref(false);
const spacedKey = computed(() => props.setup?.key.match(/.{1,4}/g)?.join(' '));

const activate = () => confirm.put(url, { onError: () => confirm.reset('code') });
const renew = () => manage.post('/profile/recovery-codes', { onFinish: () => manage.reset() });
const remove = () => manage.delete(url, { onFinish: () => manage.reset() });

async function copy() {
    if (!props.codes || !navigator.clipboard) return;
    await navigator.clipboard.writeText(props.codes.join('\n'));
    copied.value = true;
}
</script>

<template>
    <AppLayout title="Verificación en dos pasos" :workspace="workspace" section="more" back="/profile">
        <div class="max-w-[520px] pt-6">
            <template v-if="codes">
                <h2 class="section-title">Guarda tus códigos de respaldo</h2>
                <p class="mt-3">
                    La verificación está activa. Si pierdes tu teléfono, solo podrás entrar con uno de estos códigos.
                    Cada uno sirve una vez y <strong>no se vuelven a mostrar</strong>.
                </p>
                <ul class="mt-5 grid gap-x-6 gap-y-2 font-mono text-[19px] font-semibold min-[400px]:grid-cols-2">
                    <li v-for="code in codes" :key="code">{{ code }}</li>
                </ul>
                <p class="mt-5 text-[15px] text-muted">
                    Anótalos en papel o en un lugar que no dependa de tu teléfono.
                </p>
                <button type="button" class="btn-secondary mt-5" @click="copy">
                    {{ copied ? 'Copiados' : 'Copiar códigos' }}
                </button>
                <Link href="/profile" class="btn-primary mt-3">Ya los guardé</Link>
            </template>

            <template v-else-if="state.enabled">
                <p>
                    Está <strong>activa</strong>. Al entrar te pedimos tu contraseña y un código de tu teléfono. En los
                    equipos donde elegiste mantener tu sesión no lo pedimos cada vez.
                </p>
                <p class="mt-4" :class="{ 'font-semibold text-out': state.codesLeft < 3 }">
                    {{
                        state.codesLeft === 1
                            ? 'Te queda 1 código de respaldo.'
                            : `Te quedan ${state.codesLeft} códigos de respaldo.`
                    }}
                </p>
                <form class="mt-8 grid gap-5" @submit.prevent="renew">
                    <h2 class="section-title">Hacer cambios</h2>
                    <TextField
                        v-model="manage.current"
                        label="Contraseña actual"
                        type="password"
                        autocomplete="current-password"
                        required
                        hint="La pedimos para crear códigos nuevos o para desactivarla."
                        :error="manage.errors.current"
                    />
                    <button class="btn-secondary" :disabled="manage.processing">Crear códigos nuevos</button>
                    <button
                        type="button"
                        class="link justify-self-start text-out"
                        :disabled="manage.processing"
                        @click="dialog?.open()"
                    >
                        Desactivar verificación
                    </button>
                </form>
                <ConfirmDialog ref="dialog" title="¿Desactivar la verificación?" action="Desactivar" @confirm="remove">
                    Para entrar a tu cuenta bastará con tu contraseña.
                </ConfirmDialog>
            </template>

            <template v-else-if="setup">
                <ol class="grid gap-8">
                    <li>
                        <h2 class="section-title">1. Agrega Fynance a tu app de códigos</h2>
                        <p class="mt-3">
                            Sirve Google Authenticator, Microsoft Authenticator, Contraseñas de Apple o cualquier otra.
                            Escanea esta imagen:
                        </p>
                        <svg
                            role="img"
                            aria-label="Código QR para tu app de códigos"
                            :viewBox="`-4 -4 ${setup.qr.size + 8} ${setup.qr.size + 8}`"
                            shape-rendering="crispEdges"
                            class="mt-4 w-full max-w-[260px] bg-white"
                        >
                            <path :d="setup.qr.path" fill="#000" />
                        </svg>
                        <p class="mt-2">
                            ¿Estás en ese mismo teléfono?
                            <a :href="setup.link" class="link min-h-0">Ábrela desde aquí</a>
                        </p>
                        <details class="mt-2">
                            <summary class="flex min-h-12 items-center font-semibold underline underline-offset-4">
                                Escribir la clave a mano
                            </summary>
                            <p class="font-mono break-words" data-testid="key">{{ spacedKey }}</p>
                        </details>
                    </li>
                    <li>
                        <h2 class="section-title">2. Comprueba que funciona</h2>
                        <form class="mt-4 grid gap-5" @submit.prevent="activate">
                            <TextField
                                v-model="confirm.code"
                                label="Código de 6 dígitos"
                                inputmode="numeric"
                                autocomplete="one-time-code"
                                required
                                :error="confirm.errors.code"
                            />
                            <TextField
                                v-model="confirm.current"
                                label="Contraseña actual"
                                type="password"
                                autocomplete="current-password"
                                required
                                hint="Cerraremos tu sesión en los demás equipos."
                                :error="confirm.errors.current"
                            />
                            <button class="btn-primary" :disabled="confirm.processing">
                                {{ confirm.processing ? 'Activando…' : 'Activar' }}
                            </button>
                        </form>
                    </li>
                </ol>
            </template>

            <template v-else>
                <p>
                    Además de tu contraseña, te pediremos un código que cambia cada 30 segundos en tu teléfono. Así,
                    quien averigüe tu contraseña no podrá ver tus cuentas.
                </p>
                <p class="mt-4">Necesitas una app de códigos en tu teléfono, como Google Authenticator.</p>
                <button class="btn-primary mt-7" :disabled="start.processing" @click="start.post(url)">Empezar</button>
            </template>
        </div>
    </AppLayout>
</template>
