<script setup lang="ts">
import { Link, router } from '@inertiajs/vue3';
import { computed, ref } from 'vue';
import { addDays, dayMonth, dayNumber, daysBetween, weekdayName } from '@/lib/dates';
import type { ChoreTurn, Member } from '@/types';

const props = defineProps<{
    week: { from: string; previous: string | null; next: string | null };
    turns: ChoreTurn[];
    members: Member[];
    me: string;
    base: string;
    today: string;
}>();

const ANYONE = 'anyone';
const days = computed(() => Array.from({ length: 7 }, (_, i) => addDays(props.week.from, i)));
// A finished turn belongs to whoever did it, like in the balance.
const ownerOf = (t: ChoreTurn) => t.done_by ?? t.member_id ?? ANYONE;
const people = computed(() => {
    const names = new Map<string, string>([[props.me, 'Tú']]);
    for (const m of props.members) if (m.id !== props.me) names.set(m.id, m.name);
    // People who left keep a column in the weeks they took part in.
    for (const t of props.turns)
        if (ownerOf(t) !== ANYONE && !names.has(ownerOf(t))) names.set(ownerOf(t), t.done_by ? t.done_name : t.member);
    if (props.turns.some((t) => ownerOf(t) === ANYONE)) names.set(ANYONE, 'Quien pueda');
    return [...names].map(([id, name]) => ({ id, name }));
});
const cells = computed(() => {
    const map = new Map<string, ChoreTurn[]>();
    for (const t of props.turns) {
        const key = `${t.due_on} ${ownerOf(t)}`;
        map.set(key, [...(map.get(key) ?? []), t]);
    }
    return map;
});
const title = computed(() => {
    const away = daysBetween(props.today, props.week.from);
    if (away > 0) return 'Próxima semana';
    if (away > -7) return 'Esta semana';
    return away > -14 ? 'Semana pasada' : `Semana del ${dayMonth(props.week.from)}`;
});
const isOpen = (t: ChoreTurn) => !t.done_by && !t.skipped;
const note = (t: ChoreTurn) => {
    if (t.done_by) return 'Hecha';
    if (t.skipped) return 'No se hace';
    if (t.due_on < props.today) return 'Sin hacer';
    return t.asked ? `Falta que ${t.asked} acepte` : t.declined ? `${t.declined} no puede` : '';
};
const canFinish = (t: ChoreTurn) => isOpen(t) && t.due_on === props.today && (!t.member_id || t.member_id === props.me);

const busy = ref(false);
const finish = (t: ChoreTurn) =>
    router.put(
        `${props.base}/turns/${t.id}`,
        { status: 'done' },
        { preserveScroll: true, onStart: () => (busy.value = true), onFinish: () => (busy.value = false) },
    );
</script>

<template>
    <section class="pt-7">
        <h2 class="text-xl font-extrabold">{{ title }}</h2>
        <nav aria-label="Semana" class="flex justify-between gap-6">
            <Link v-if="week.previous" :href="`${base}/chores?week=${week.previous}`" preserve-scroll class="link"
                >Semana anterior</Link
            >
            <Link v-if="week.next" :href="`${base}/chores?week=${week.next}`" preserve-scroll class="link ml-auto"
                >Semana siguiente</Link
            >
        </nav>
        <div
            role="region"
            aria-label="Tabla de la semana"
            tabindex="0"
            class="mt-1 overflow-x-auto rounded-lg border border-line"
        >
            <table class="w-full table-fixed border-collapse" :style="{ minWidth: `${56 + people.length * 88}px` }">
                <thead>
                    <tr>
                        <th scope="col" class="sticky left-0 z-1 w-14 bg-wash"><span class="sr-only">Día</span></th>
                        <th
                            v-for="p in people"
                            :key="p.id"
                            scope="col"
                            class="border-l border-line bg-wash px-1.5 py-2.5 text-[15px] leading-tight font-extrabold wrap-anywhere"
                        >
                            {{ p.name }}
                        </th>
                    </tr>
                </thead>
                <tbody>
                    <tr
                        v-for="day in days"
                        :key="day"
                        :aria-current="day === today ? 'date' : undefined"
                        class="border-t border-line"
                    >
                        <th
                            scope="row"
                            class="sticky left-0 z-1 py-2 text-center align-top leading-tight"
                            :class="day === today ? 'bg-ink text-paper' : 'bg-paper'"
                        >
                            <span class="block text-[14px] font-semibold">{{ weekdayName(day) }}</span>
                            <span class="block text-xl font-extrabold tabular-nums">{{ dayNumber(day) }}</span>
                            <span v-if="day === today" class="block text-[13px] font-semibold">Hoy</span>
                        </th>
                        <td
                            v-for="p in people"
                            :key="p.id"
                            class="h-[60px] border-l border-line p-1 align-top"
                            :class="{ 'bg-wash/60': day === today }"
                        >
                            <div v-for="t in cells.get(`${day} ${p.id}`)" :key="t.id" class="mb-1 last:mb-0">
                                <Link
                                    :href="`${base}/turns/${t.id}`"
                                    class="flex min-h-11 flex-col justify-center rounded-md px-2 py-1.5 text-[15px] leading-tight wrap-anywhere hover:underline"
                                    :class="
                                        isOpen(t) && day >= today
                                            ? p.id === me
                                                ? 'bg-space font-extrabold text-onspace'
                                                : 'bg-wash font-semibold'
                                            : 'text-muted'
                                    "
                                >
                                    {{ t.name }}
                                    <span v-if="note(t)" class="text-[13px] font-semibold"
                                        ><span v-if="t.done_by" aria-hidden="true">✓ </span>{{ note(t) }}</span
                                    >
                                </Link>
                                <button
                                    v-if="canFinish(t)"
                                    type="button"
                                    class="mt-1 min-h-11 w-full rounded-md border-2 border-ink px-1 text-[15px] leading-tight font-extrabold hover:bg-wash disabled:opacity-60"
                                    :disabled="busy"
                                    :aria-label="`Ya la hice: ${t.name}`"
                                    @click="finish(t)"
                                >
                                    Ya la hice
                                </button>
                            </div>
                        </td>
                    </tr>
                </tbody>
            </table>
        </div>
    </section>
</template>
