<script setup lang="ts">
import { Link, useForm } from '@inertiajs/vue3';
import { computed, reactive, ref } from 'vue';
import AppLayout from '@/layouts/AppLayout.vue';
import { monthLabel } from '@/lib/dates';
import { formatMoney, parseMoney, sumMoney } from '@/lib/money';
import type { Workspace } from '@/types';

interface Detail {
    id: string;
    name: string;
    limit: string | null;
    previous: string | null;
    spent: string;
    remaining: string | null;
}

interface Line {
    id: string;
    name: string;
    limit: string | null;
    previous: string | null;
    spent: string;
    percent: number;
    remaining: string | null;
    detailed: boolean;
    details: Detail[];
    undetailed: string;
}

interface Draft {
    key: number;
    id: string;
    name: string;
    limit: string;
    schedule: string;
    error: string;
}

interface Scheduled {
    id: string;
    category_id: string;
    concept_id: string | null;
    name: string;
    amount: string | null;
}

interface Item {
    id: string;
    limit: string;
    details: { id: string; name: string; limit: string; schedule: string }[];
}

const props = defineProps<{
    workspace: Workspace;
    budget: {
        month: string;
        lines: Line[];
        planned: boolean;
        limit: string;
        spent: string;
        remaining: string;
        unplanned: string;
    };
    scheduled: Scheduled[];
    canEdit: boolean;
    previousMonth: string;
    nextMonth: string | null;
}>();

const base = computed(() => `/w/${props.workspace.id}`);
const month = computed(() => monthLabel(props.budget.month));
const monthName = (value: string) => monthLabel(value).split(' ')[0];
const over = (amount: string) => amount.startsWith('-');
const total = computed(() => formatMoney(props.budget.remaining.replace('-', '')).split('.'));
const planned = computed(() => props.budget.lines.filter((l) => l.limit !== null));
const unplanned = computed(() => props.budget.lines.filter((l) => l.limit === null && !/^0+\.0+$/.test(l.spent)));
const canCopy = computed(() => props.budget.lines.some((l) => l.previous !== null));

const editing = ref(false);
const limits = reactive<Record<string, string>>({});
const invalid = reactive<Record<string, boolean>>({});
const drafts = reactive<Record<string, Draft[]>>({});
let lastKey = 0;
const isZero = (amount: string) => /^-?0+(\.0+)?$/.test(amount);
const editable = (amount: string | null) => (amount === null ? '' : formatMoney(amount).slice(1).replace(/\.00$/, ''));
const draftTotal = (line: Line) => formatMoney(sumMoney(drafts[line.id]!.map((d) => parseMoney(d.limit) ?? '0.00')));
const suggestions = (line: Line) =>
    line.detailed
        ? props.scheduled.filter(
              (s) =>
                  s.category_id === line.id &&
                  !drafts[line.id]?.some(
                      (d) =>
                          d.schedule === s.id ||
                          (d.id !== '' && d.id === s.concept_id) ||
                          d.name.trim().toLowerCase() === s.name.toLowerCase(),
                  ),
          )
        : [];

function addDetail(line: Line, from?: Scheduled) {
    const list = (drafts[line.id] ??= []);
    const first = list.length === 0 && !from;
    list.push({
        key: ++lastKey,
        id: from?.concept_id ?? '',
        name: from?.name ?? '',
        limit: from ? editable(from.amount) : first ? (limits[line.id] ?? '') : '',
        schedule: from?.id ?? '',
        error: '',
    });
}

function removeDetail(line: Line, key: number) {
    const list = drafts[line.id]!.filter((d) => d.key !== key);
    if (list.length === 0) limits[line.id] = '';
    drafts[line.id] = list;
}

function checkDetail(list: Draft[], draft: Draft) {
    const name = draft.name.trim().toLowerCase();
    const limit = parseMoney(draft.limit);
    if (!name) return 'Escribe qué es.';
    if (list.some((d) => d !== draft && d.name.trim().toLowerCase() === name)) return 'Ese nombre está repetido.';
    return limit === null || limit.startsWith('-') ? 'Revisa el monto. Por ejemplo: 1,500' : '';
}

const form = useForm<{ month: string; items: Item[] }>({ month: '', items: [] });
const error = computed(() => Object.values(form.errors)[0]);

function edit(source: 'limit' | 'previous') {
    for (const line of props.budget.lines) {
        limits[line.id] = editable(line[source]);
        drafts[line.id] = line.details
            .filter((d) => d[source] !== null)
            .map((d) => ({
                key: ++lastKey,
                id: d.id,
                name: d.name,
                limit: editable(d[source]),
                schedule: '',
                error: '',
            }));
        invalid[line.id] = false;
    }
    form.clearErrors();
    editing.value = true;
}

function save() {
    const items: Item[] = [];
    let valid = true;
    for (const line of props.budget.lines) {
        const list = drafts[line.id] ?? [];
        if (list.length) {
            for (const d of list) if ((d.error = checkDetail(list, d))) valid = false;
            const details = list.map((d) => ({
                id: d.id,
                name: d.name.trim(),
                limit: parseMoney(d.limit) ?? '0.00',
                schedule: d.schedule,
            }));
            items.push({ id: line.id, limit: '0.00', details });
            continue;
        }
        const text = (limits[line.id] ?? '').trim();
        const limit = text ? parseMoney(text) : null;
        invalid[line.id] = text !== '' && (limit === null || limit.startsWith('-'));
        if (invalid[line.id]) valid = false;
        else if (limit !== null) items.push({ id: line.id, limit, details: [] });
    }
    if (!valid) return;
    form.month = props.budget.month;
    form.items = items;
    form.put(`${base.value}/budget`, { onSuccess: () => (editing.value = false) });
}
</script>

<template>
    <AppLayout title="Presupuesto" :workspace="workspace" section="plan" :back="`${base}/plan`" :focused="editing">
        <template #hero>
            <nav aria-label="Mes" class="mt-1 flex flex-wrap items-center gap-x-6 font-semibold">
                <Link :href="`${base}/budget?month=${previousMonth}`" class="link">{{ monthName(previousMonth) }}</Link>
                <span aria-current="true" class="font-extrabold">{{ month }}</span>
                <Link v-if="nextMonth" :href="`${base}/budget?month=${nextMonth}`" class="link">{{
                    monthName(nextMonth)
                }}</Link>
            </nav>
            <div v-if="budget.planned" class="mt-4">
                <p class="font-semibold">{{ over(budget.remaining) ? 'Superaste el presupuesto por' : 'Te quedan' }}</p>
                <p
                    class="text-[clamp(44px,14vw,68px)] leading-[1.05] font-extrabold tracking-[-0.03em] tabular-nums md:text-[clamp(64px,8vw,92px)]"
                >
                    {{ total[0] }}<small class="text-[0.5em] tracking-normal">.{{ total[1] }}</small>
                </p>
                <p class="mt-2 font-semibold tabular-nums">
                    Gastaste {{ formatMoney(budget.spent) }} de {{ formatMoney(budget.limit) }}
                </p>
            </div>
            <p v-else class="mt-4 text-[24px] leading-tight font-extrabold">Aún no hay presupuesto para este mes</p>
        </template>

        <form v-if="editing" class="max-w-[640px] pt-6 max-md:pb-10" @submit.prevent="save">
            <p>
                Escribe cuánto quieres gastar como máximo. Deja vacío lo que no quieras limitar. Con «Detallar» repartes
                una categoría en partes, por ejemplo cada suscripción.
            </p>
            <ul class="mt-4">
                <li v-for="line in budget.lines" :key="line.id" class="border-b border-line py-3">
                    <div class="flex items-center justify-between gap-4">
                        <span v-if="drafts[line.id]?.length" class="font-semibold">{{ line.name }}</span>
                        <label v-else :for="`limit-${line.id}`" class="font-semibold">{{ line.name }}</label>
                        <span v-if="drafts[line.id]?.length" class="font-extrabold tabular-nums">{{
                            draftTotal(line)
                        }}</span>
                        <input
                            v-else
                            :id="`limit-${line.id}`"
                            v-model="limits[line.id]"
                            class="field w-36 text-right tabular-nums"
                            inputmode="decimal"
                            autocomplete="off"
                            placeholder="Sin límite"
                            :aria-invalid="invalid[line.id]"
                            @input="invalid[line.id] = false"
                            :aria-describedby="invalid[line.id] ? `error-${line.id}` : undefined"
                        />
                    </div>
                    <p
                        v-if="invalid[line.id]"
                        :id="`error-${line.id}`"
                        role="alert"
                        class="mt-1 text-right font-semibold text-out"
                    >
                        Revisa el monto. Por ejemplo: 1,500
                    </p>
                    <ul v-if="drafts[line.id]?.length" class="mt-2 grid gap-2">
                        <li v-for="d in drafts[line.id]" :key="d.key">
                            <div class="flex items-center gap-2">
                                <input
                                    v-model="d.name"
                                    class="field min-w-0 flex-1"
                                    maxlength="60"
                                    autocomplete="off"
                                    placeholder="¿Qué es?"
                                    :aria-label="`Detalle de ${line.name}`"
                                    :aria-invalid="!!d.error"
                                    :aria-describedby="d.error ? `detail-error-${d.key}` : undefined"
                                    @input="d.error = ''"
                                />
                                <input
                                    v-model="d.limit"
                                    class="field w-26 text-right tabular-nums sm:w-36"
                                    inputmode="decimal"
                                    autocomplete="off"
                                    placeholder="Monto"
                                    :aria-label="`Monto de ${d.name || 'este detalle'}`"
                                    :aria-invalid="!!d.error"
                                    @input="d.error = ''"
                                />
                                <button
                                    type="button"
                                    class="grid size-11 shrink-0 cursor-pointer place-items-center text-[24px] leading-none"
                                    :aria-label="`Quitar ${d.name || 'este detalle'}`"
                                    title="Quitar"
                                    @click="removeDetail(line, d.key)"
                                >
                                    ×
                                </button>
                            </div>
                            <p
                                v-if="d.error"
                                :id="`detail-error-${d.key}`"
                                role="alert"
                                class="mt-1 font-semibold text-out"
                            >
                                {{ d.error }}
                            </p>
                        </li>
                    </ul>
                    <div v-if="line.detailed" class="mt-1 flex flex-wrap gap-x-6">
                        <button
                            type="button"
                            class="link"
                            :aria-label="`Añadir detalle a ${line.name}`"
                            @click="addDetail(line)"
                        >
                            {{ drafts[line.id]?.length ? 'Añadir otro' : 'Detallar' }}
                        </button>
                        <button
                            v-for="s in suggestions(line)"
                            :key="s.id"
                            type="button"
                            class="link"
                            @click="addDetail(line, s)"
                        >
                            Añadir {{ s.name }}{{ s.amount ? ` (${formatMoney(s.amount)})` : '' }}
                        </button>
                    </div>
                </li>
            </ul>
            <div
                class="fixed inset-x-0 bottom-0 z-10 bg-paper px-5 pt-3 pb-[max(14px,env(safe-area-inset-bottom))] md:static md:px-0 md:pt-6"
            >
                <p v-if="error" role="alert" class="mb-2.5 font-semibold text-out">{{ error }}</p>
                <button class="btn-primary" :disabled="form.processing">
                    {{ form.processing ? 'Guardando…' : 'Guardar presupuesto' }}
                </button>
                <button type="button" class="link w-full justify-center" @click="editing = false">Cancelar</button>
            </div>
        </form>

        <div v-else class="columns">
            <section class="pt-6">
                <ul v-if="budget.planned">
                    <li v-for="line in planned" :key="line.id" class="border-b border-line py-3.5">
                        <div class="flex items-baseline justify-between gap-4">
                            <span class="font-semibold">{{ line.name }}</span>
                            <span class="text-right font-semibold tabular-nums">{{
                                over(line.remaining!)
                                    ? `Superado por ${formatMoney(line.remaining!.slice(1))}`
                                    : `Quedan ${formatMoney(line.remaining!)}`
                            }}</span>
                        </div>
                        <div class="mt-2 h-2.5 bg-wash" aria-hidden="true">
                            <div
                                class="h-full"
                                :class="over(line.remaining!) ? 'bg-ink' : 'bg-space'"
                                :style="{ width: `${over(line.remaining!) ? 100 : line.percent}%` }"
                            />
                        </div>
                        <p class="mt-1.5 text-[15px] text-muted tabular-nums">
                            {{ formatMoney(line.spent) }} de {{ formatMoney(line.limit!) }}
                        </p>
                        <details v-if="line.details.length">
                            <summary class="link cursor-pointer" :aria-label="`Ver detalle de ${line.name}`">
                                Ver detalle
                            </summary>
                            <ul class="pb-1">
                                <li v-for="d in line.details" :key="d.id" class="flex justify-between gap-4 py-2">
                                    <span class="min-w-0 wrap-anywhere">
                                        {{ d.name }}
                                        <span class="block text-[15px] text-muted tabular-nums">
                                            {{ formatMoney(d.spent)
                                            }}{{
                                                d.limit === null ? ' sin presupuesto' : ` de ${formatMoney(d.limit)}`
                                            }}
                                        </span>
                                    </span>
                                    <span v-if="d.remaining !== null" class="shrink-0 text-right tabular-nums">{{
                                        over(d.remaining)
                                            ? `Superado por ${formatMoney(d.remaining.slice(1))}`
                                            : `Quedan ${formatMoney(d.remaining)}`
                                    }}</span>
                                </li>
                                <li v-if="!isZero(line.undetailed)" class="flex justify-between gap-4 py-2 text-muted">
                                    <span>Sin detalle</span>
                                    <span class="tabular-nums">{{ formatMoney(line.undetailed) }}</span>
                                </li>
                            </ul>
                        </details>
                    </li>
                </ul>
                <template v-if="canEdit">
                    <button type="button" :class="budget.planned ? 'link mt-3' : 'btn-primary'" @click="edit('limit')">
                        {{ budget.planned ? 'Cambiar presupuesto' : 'Hacer presupuesto' }}
                    </button>
                    <button
                        v-if="!budget.planned && canCopy"
                        type="button"
                        class="link mt-1.5"
                        @click="edit('previous')"
                    >
                        Empezar con el de {{ monthLabel(previousMonth).toLowerCase() }}
                    </button>
                </template>
                <p v-else-if="!budget.planned">
                    {{ workspace.role === 'member' ? 'Quien administra el hogar puede hacerlo.' : 'Este mes ya pasó.' }}
                </p>
            </section>
            <section v-if="unplanned.length" class="pt-9 md:pt-6">
                <h2 class="section-title">Sin presupuesto</h2>
                <ul>
                    <li v-for="line in unplanned" :key="line.id" class="row">
                        <span class="font-semibold">{{ line.name }}</span>
                        <span class="amount">{{ formatMoney(line.spent) }}</span>
                    </li>
                </ul>
            </section>
        </div>
    </AppLayout>
</template>
