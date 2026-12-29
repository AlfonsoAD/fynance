<script setup lang="ts">
import { router, useForm } from '@inertiajs/vue3';
import { onMounted, ref } from 'vue';
import AppLayout from '@/layouts/AppLayout.vue';
import { pushState, turnOff, turnOn, type PushState } from '@/lib/push';
import type { Workspace } from '@/types';

type Topic = 'payments' | 'chores' | 'swaps';
const props = defineProps<{ workspace: Workspace; settings: Record<Topic, boolean>; publicKey: string }>();

const url = '/profile/notifications';
const state = ref<PushState>('checking');
const busy = ref(false);
const failed = ref(false);
const unsaved = ref(false);
const trial = useForm<{ test?: string }>({});
const topics: { key: Topic; label: string; note: string }[] = [
    { key: 'payments', label: 'Pagos por vencer', note: 'Un día antes y el mismo día, si falta pagarlos' },
    { key: 'chores', label: 'Lo que me toca en casa', note: 'Por la mañana, si tienes algo pendiente' },
    { key: 'swaps', label: 'Me piden un cambio de turno', note: 'En el momento' },
];

onMounted(async () => (state.value = props.publicKey ? await pushState() : 'unsupported'));

async function change(action: () => Promise<PushState>) {
    busy.value = true;
    failed.value = false;
    try {
        state.value = await action();
    } catch {
        failed.value = true;
        state.value = await pushState();
    }
    busy.value = false;
}

function choose(topic: Topic, wanted: boolean) {
    unsaved.value = false;
    router.put(
        url,
        { ...props.settings, [topic]: wanted },
        { preserveScroll: true, preserveState: true, onError: () => (unsaved.value = true) },
    );
}
</script>

<template>
    <AppLayout title="Avisos" :workspace="workspace" section="more" :back="`/w/${workspace.id}/more`">
        <div class="max-w-[520px] pt-6">
            <p>
                Te avisamos aunque la app esté cerrada: un resumen a las 8 de la mañana, solo si hay algo pendiente.
                Nunca mostramos montos en el aviso.
            </p>

            <section class="mt-7" aria-live="polite">
                <h2 class="section-title">En este equipo</h2>
                <p v-if="!publicKey" class="mt-3">Los avisos todavía no están configurados en el servidor.</p>
                <p v-else-if="state === 'checking'" class="mt-3 text-muted">Revisando…</p>
                <template v-else-if="state === 'install'">
                    <p class="mt-3">En iPhone, primero agrega Fynance a tu pantalla de inicio:</p>
                    <ol class="mt-2 list-decimal pl-6">
                        <li>Abre esta página en Safari.</li>
                        <li>Toca Compartir y luego Agregar a inicio.</li>
                        <li>Abre Fynance desde el ícono nuevo y regresa aquí.</li>
                    </ol>
                </template>
                <p v-else-if="state === 'unsupported'" class="mt-3">Este navegador no puede recibir avisos.</p>
                <p v-else-if="state === 'denied'" class="mt-3">
                    Bloqueaste los avisos de Fynance. Permítelos en los ajustes del navegador y vuelve a abrir esta
                    página.
                </p>
                <template v-else-if="state === 'off'">
                    <p class="mt-3">Están desactivados.</p>
                    <button class="btn-primary mt-4" :disabled="busy" @click="change(() => turnOn(publicKey))">
                        {{ busy ? 'Activando…' : 'Activar avisos' }}
                    </button>
                </template>
                <template v-else>
                    <p class="mt-3">Están activados.</p>
                    <button class="btn-secondary mt-4" :disabled="trial.processing" @click="trial.post(`${url}/test`)">
                        {{ trial.processing ? 'Enviando…' : 'Enviar un aviso de prueba' }}
                    </button>
                    <p v-if="trial.errors.test" role="alert" class="mt-2 font-semibold text-out">
                        {{ trial.errors.test }}
                    </p>
                    <button type="button" class="link mt-2" :disabled="busy" @click="change(turnOff)">
                        Desactivar en este equipo
                    </button>
                </template>
                <p v-if="failed" role="alert" class="mt-3 font-semibold text-out">
                    No se pudieron activar. Revisa tu conexión e inténtalo de nuevo.
                </p>
            </section>

            <fieldset v-if="publicKey" class="mt-9">
                <legend class="section-title w-full">Qué quiero saber</legend>
                <label v-for="topic in topics" :key="topic.key" class="row cursor-pointer">
                    <span>
                        <span class="block font-semibold">{{ topic.label }}</span>
                        <span class="text-[15px] text-muted">{{ topic.note }}</span>
                    </span>
                    <input
                        type="checkbox"
                        class="size-[22px] shrink-0 accent-ink"
                        :checked="settings[topic.key]"
                        @change="choose(topic.key, ($event.target as HTMLInputElement).checked)"
                    />
                </label>
                <p v-if="unsaved" role="alert" class="mt-3 font-semibold text-out">No se guardó. Inténtalo de nuevo.</p>
                <p class="mt-3 text-[15px] text-muted">Esto vale para todos tus equipos.</p>
            </fieldset>
        </div>
    </AppLayout>
</template>
