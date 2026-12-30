<script setup lang="ts">
import { Link, router, usePage } from '@inertiajs/vue3';
import { computed, ref } from 'vue';
import TurnRow from '@/components/TurnRow.vue';
import AppLayout from '@/layouts/AppLayout.vue';
import { choreNote, effortLabel, turnNote } from '@/lib/chores';
import { shortDate } from '@/lib/dates';
import type { Chore, ChoreLoad, ChoreTurn, Workspace } from '@/types';

const props = defineProps<{
    workspace: Workspace;
    me: string;
    chores: Chore[];
    pending: ChoreTurn[];
    recent: ChoreTurn[];
    balance: ChoreLoad[];
    balanceDays: number;
    canManage: boolean;
    today: string;
}>();

const base = computed(() => `/w/${props.workspace.id}`);
const now = computed(() => props.pending.filter((t) => t.due_on <= props.today));
const mine = computed(() => now.value.filter((t) => t.member_id === props.me));
const asked = computed(() => props.pending.filter((t) => t.asked_id === props.me));
const groups = computed(() =>
    [
        { title: 'Te toca', items: mine.value, canFinish: true },
        { title: 'Quien pueda', items: now.value.filter((t) => !t.member_id), canFinish: true },
        {
            title: 'Les toca a los demás',
            items: now.value.filter((t) => t.member_id && t.member_id !== props.me && t.asked_id !== props.me),
            canFinish: false,
        },
    ].filter((g) => g.items.length),
);
const upcoming = computed(() => props.pending.filter((t) => t.due_on > props.today && t.asked_id !== props.me));
const showAll = ref(false);
const visibleUpcoming = computed(() =>
    showAll.value ? upcoming.value : upcoming.value.filter((t) => t.member_id === props.me),
);
const most = computed(() => Math.max(1, ...props.balance.map((b) => b.points)));
const hasBalance = computed(() => props.balance.some((b) => b.turns > 0));
const error = computed(() => (usePage().props.errors as Record<string, string> | undefined)?.turn);

const busy = ref(false);
const options = {
    preserveScroll: true,
    onStart: () => (busy.value = true),
    onFinish: () => (busy.value = false),
};
const accept = (t: ChoreTurn) => router.put(`${base.value}/turns/${t.id}/assignment`, {}, options);
const decline = (t: ChoreTurn) => router.delete(`${base.value}/turns/${t.id}/assignment`, options);
</script>

<template>
    <AppLayout title="Quehaceres" :workspace="workspace" section="chores">
        <template #hero>
            <p v-if="chores.length" class="mt-3 text-[19px] font-semibold">
                {{
                    mine.length
                        ? `Te ${mine.length === 1 ? 'toca 1 tarea' : `tocan ${mine.length} tareas`} hoy.`
                        : 'Hoy no te toca nada.'
                }}
            </p>
        </template>

        <p v-if="error" role="alert" class="pt-5 font-semibold text-out">{{ error }}</p>
        <div v-if="!chores.length && !recent.length" class="max-w-[560px] pt-5">
            <template v-if="canManage">
                <p>Agrega lo que hay que hacer en casa y cada cuándo. La app reparte los turnos.</p>
                <Link :href="`${base}/chores/create`" class="btn-primary mt-5">Agregar la primera tarea</Link>
            </template>
            <p v-else>Quien administra el hogar todavía no agrega tareas.</p>
        </div>
        <div v-else class="columns">
            <div>
                <section v-if="asked.length" class="pt-7">
                    <h2 class="section-title">Te piden que lo hagas</h2>
                    <ul>
                        <li v-for="t in asked" :key="t.id" class="border-b border-line py-3">
                            <p class="font-semibold wrap-anywhere">{{ t.name }}</p>
                            <p class="text-[15px] text-muted">{{ turnNote({ ...t, asked: '' }, today, me) }}</p>
                            <div class="flex flex-wrap gap-x-6">
                                <button
                                    type="button"
                                    class="link"
                                    :disabled="busy"
                                    :aria-label="`Aceptar ${t.name}`"
                                    @click="accept(t)"
                                >
                                    Sí, yo lo hago
                                </button>
                                <button
                                    type="button"
                                    class="link"
                                    :disabled="busy"
                                    :aria-label="`Rechazar ${t.name}`"
                                    @click="decline(t)"
                                >
                                    No puedo
                                </button>
                            </div>
                        </li>
                    </ul>
                </section>
                <section v-for="group in groups" :key="group.title" class="pt-7">
                    <h2 class="section-title">{{ group.title }}</h2>
                    <ul>
                        <TurnRow
                            v-for="t in group.items"
                            :key="t.id"
                            :turn="t"
                            :base="base"
                            :me="me"
                            :today="today"
                            :can-finish="group.canFinish"
                        />
                    </ul>
                </section>
                <p v-if="!groups.length && !asked.length" class="pt-7">No hay nada pendiente para hoy.</p>
                <section v-if="upcoming.length" class="pt-7">
                    <h2 class="section-title">En los próximos 7 días</h2>
                    <ul>
                        <TurnRow
                            v-for="t in visibleUpcoming"
                            :key="t.id"
                            :turn="t"
                            :base="base"
                            :me="me"
                            :today="today"
                        />
                    </ul>
                    <p v-if="!visibleUpcoming.length" class="pt-3">No te toca nada.</p>
                    <button
                        v-if="showAll || visibleUpcoming.length < upcoming.length"
                        type="button"
                        class="link"
                        :aria-expanded="showAll"
                        @click="showAll = !showAll"
                    >
                        {{ showAll ? 'Ver solo lo mío' : 'Ver lo de todos' }}
                    </button>
                </section>
                <section v-if="recent.length" class="pt-9">
                    <h2 class="section-title">Hechas hace poco</h2>
                    <ul>
                        <li v-for="t in recent" :key="t.id">
                            <Link :href="`${base}/turns/${t.id}`" class="row group">
                                <span class="min-w-0 wrap-anywhere">
                                    <span class="block font-semibold group-hover:underline">{{ t.name }}</span>
                                    <span class="text-[15px] text-muted"
                                        >{{ t.done_by === me ? 'Tú' : t.done_name }} ·
                                        {{ shortDate(t.done_on!, today) }}</span
                                    >
                                </span>
                            </Link>
                        </li>
                    </ul>
                </section>
            </div>
            <div>
                <section class="pt-9 md:pt-7">
                    <h2 class="section-title">Cómo va el reparto</h2>
                    <ul v-if="hasBalance">
                        <li v-for="b in balance" :key="b.member_id" class="border-b border-line py-3">
                            <span class="flex justify-between gap-4">
                                <span class="min-w-0 font-semibold wrap-anywhere">{{ b.name }}</span>
                                <span class="amount">{{ b.points }} {{ b.points === 1 ? 'punto' : 'puntos' }}</span>
                            </span>
                            <span aria-hidden="true" class="mt-1.5 block h-2 bg-wash">
                                <span class="block h-full bg-ink" :style="{ width: `${(b.points / most) * 100}%` }" />
                            </span>
                            <span class="text-[15px] text-muted"
                                >{{ b.turns }} {{ b.turns === 1 ? 'tarea hecha' : 'tareas hechas' }}</span
                            >
                        </li>
                    </ul>
                    <p class="pt-3 text-[15px] text-muted">
                        {{ hasBalance ? '' : 'Aún no hay tareas hechas. ' }}Últimos {{ balanceDays }} días. Una tarea
                        ligera vale 1 punto, una media 2 y una pesada 3.
                    </p>
                </section>
                <section class="pt-9">
                    <h2 class="section-title">Todas las tareas</h2>
                    <ul>
                        <li v-for="c in chores" :key="c.id">
                            <component
                                :is="canManage ? Link : 'div'"
                                :href="canManage ? `${base}/chores/${c.id}/edit` : undefined"
                                class="row group"
                            >
                                <span class="min-w-0 wrap-anywhere">
                                    <span class="block font-semibold" :class="{ 'group-hover:underline': canManage }">{{
                                        c.name
                                    }}</span>
                                    <span class="text-[15px] text-muted">{{ choreNote(c) }}</span>
                                </span>
                                <span class="shrink-0 text-[15px] text-muted">{{ effortLabel(c.effort) }}</span>
                            </component>
                        </li>
                    </ul>
                    <Link v-if="canManage" :href="`${base}/chores/create`" class="btn-primary mt-5"
                        >Agregar una tarea</Link
                    >
                </section>
            </div>
        </div>
    </AppLayout>
</template>
