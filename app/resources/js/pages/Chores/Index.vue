<script setup lang="ts">
import { Link, router, usePage } from '@inertiajs/vue3';
import { computed, ref } from 'vue';
import ChoreWeek from '@/components/ChoreWeek.vue';
import TurnRow from '@/components/TurnRow.vue';
import AppLayout from '@/layouts/AppLayout.vue';
import { choreNote, effortLabel, turnNote } from '@/lib/chores';
import type { Chore, ChoreLoad, ChoreTurn, Member, Workspace } from '@/types';

const props = defineProps<{
    workspace: Workspace;
    me: string;
    chores: Chore[];
    pending: ChoreTurn[];
    week: { from: string; previous: string | null; next: string | null };
    turns: ChoreTurn[];
    members: Member[];
    balance: ChoreLoad[];
    balanceDays: number;
    canManage: boolean;
    today: string;
}>();

const base = computed(() => `/w/${props.workspace.id}`);
const now = computed(() => props.pending.filter((t) => t.due_on <= props.today));
const mine = computed(() => now.value.filter((t) => t.member_id === props.me));
const asked = computed(() => props.pending.filter((t) => t.asked_id === props.me));
// Today's turns are finished from the table; these are from earlier days.
const late = computed(() =>
    now.value.filter((t) => t.due_on < props.today && (!t.member_id || t.member_id === props.me)),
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
        <div v-if="!chores.length && !hasBalance" class="max-w-[560px] pt-5">
            <template v-if="canManage">
                <p>Agrega lo que hay que hacer en casa y cada cuándo. La app reparte los turnos.</p>
                <Link :href="`${base}/chores/create`" class="btn-primary mt-5">Agregar la primera tarea</Link>
            </template>
            <p v-else>Quien administra el hogar todavía no agrega tareas.</p>
        </div>
        <template v-else>
            <div class="max-w-[640px]">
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
                <section v-if="late.length" class="pt-7">
                    <h2 class="section-title">Quedó pendiente</h2>
                    <ul>
                        <TurnRow
                            v-for="t in late"
                            :key="t.id"
                            :turn="t"
                            :base="base"
                            :me="me"
                            :today="today"
                            can-finish
                        />
                    </ul>
                </section>
            </div>
            <ChoreWeek :week="week" :turns="turns" :members="members" :me="me" :base="base" :today="today" />
            <div class="columns">
                <div>
                    <section class="pt-9">
                        <h2 class="section-title">Cómo va el reparto</h2>
                        <ul v-if="hasBalance">
                            <li v-for="b in balance" :key="b.member_id" class="border-b border-line py-3">
                                <span class="flex justify-between gap-4">
                                    <span class="min-w-0 font-semibold wrap-anywhere">{{ b.name }}</span>
                                    <span class="amount">{{ b.points }} {{ b.points === 1 ? 'punto' : 'puntos' }}</span>
                                </span>
                                <span aria-hidden="true" class="mt-1.5 block h-2 bg-wash">
                                    <span
                                        class="block h-full bg-ink"
                                        :style="{ width: `${(b.points / most) * 100}%` }"
                                    />
                                </span>
                                <span class="text-[15px] text-muted"
                                    >{{ b.turns }} {{ b.turns === 1 ? 'tarea hecha' : 'tareas hechas' }}</span
                                >
                            </li>
                        </ul>
                        <p class="pt-3 text-[15px] text-muted">
                            {{ hasBalance ? '' : 'Aún no hay tareas hechas. ' }}Últimos {{ balanceDays }} días. Una
                            tarea ligera vale 1 punto, una media 2 y una pesada 3.
                        </p>
                    </section>
                </div>
                <div>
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
                                        <span
                                            class="block font-semibold"
                                            :class="{ 'group-hover:underline': canManage }"
                                            >{{ c.name }}</span
                                        >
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
        </template>
    </AppLayout>
</template>
