<script setup lang="ts">
import { router, useForm } from '@inertiajs/vue3';
import { computed, ref, watch } from 'vue';
import AmountField from '@/components/AmountField.vue';
import ChoiceGroup from '@/components/ChoiceGroup.vue';
import ConfirmDialog from '@/components/ConfirmDialog.vue';
import SaveBar from '@/components/SaveBar.vue';
import TextField from '@/components/TextField.vue';
import AppLayout from '@/layouts/AppLayout.vue';
import { cadenceOf, cadences } from '@/lib/bills';
import { editableAmount, useMoneyForm } from '@/lib/moneyForm';
import { conceptChoices } from '@/lib/movements';
import type { Concept, Schedule, Workspace } from '@/types';

const props = defineProps<{
    workspace: Workspace;
    schedule: Schedule | null;
    categories: { id: string; name: string; kind: string }[];
    concepts: Concept[];
    today: string;
    newId: string;
}>();

const base = `/w/${props.workspace.id}`;
const s = props.schedule;
const categories = props.categories.filter((c) => c.kind === 'expense').map((c) => ({ value: c.id, label: c.name }));
const cadence = ref(s ? cadenceOf(s) : 'monthly:1');
const form = useForm({
    id: s?.id ?? props.newId,
    name: s?.name ?? '',
    amount: '',
    currency: s?.currency ?? 'MXN',
    frequency: 'monthly',
    interval: 1,
    next_on: s?.next_on ?? props.today,
    category: s?.category_id ?? '',
    concept: props.concepts.some((c) => c.id === s?.concept_id) ? s!.concept_id! : '',
});
const concepts = computed(() => conceptChoices(props.concepts, form.category));
watch(
    () => form.category,
    () => (form.concept = ''),
);
const { amount, failure, send } = useMoneyForm(form, editableAmount(s?.amount));
const amountField = ref<InstanceType<typeof AmountField>>();
const dialog = ref<InstanceType<typeof ConfirmDialog>>();
const hint = computed(() =>
    cadence.value === 'monthly:1' && Number(form.next_on.slice(8)) > 28
        ? 'En los meses más cortos se toma el último día.'
        : undefined,
);

function submit() {
    const [frequency, interval] = cadence.value.split(':');
    form.frequency = frequency!;
    form.interval = Number(interval);
    if (!send(s ? 'put' : 'post', s ? `${base}/bills/${s.id}` : `${base}/bills`)) amountField.value?.focus();
}
</script>

<template>
    <AppLayout
        :title="s ? 'Editar pago' : 'Agregar un pago'"
        :workspace="workspace"
        section="home"
        :back="`${base}/bills`"
        focused
    >
        <template #hero>
            <AmountField
                ref="amountField"
                v-model="amount"
                form="bill"
                :currency="form.currency"
                label="¿Cuánto es cada vez?"
                :error="form.errors.amount"
            />
        </template>
        <form id="bill" class="columns" @submit.prevent="submit">
            <div class="grid content-start gap-6 pt-6">
                <TextField
                    v-model="form.name"
                    label="¿Qué es?"
                    maxlength="60"
                    required
                    placeholder="Luz, renta, Netflix"
                    :error="form.errors.name"
                />
                <ChoiceGroup v-model="cadence" label="¿Cada cuándo?" :options="cadences" />
                <TextField
                    v-model="form.next_on"
                    :label="cadence === 'once:1' ? '¿Cuándo vence?' : '¿Cuándo vence el siguiente?'"
                    type="date"
                    :min="s ? today : undefined"
                    required
                    :hint="hint"
                    :error="form.errors.next_on"
                />
            </div>
            <div class="mt-6 grid content-start gap-6 max-md:pb-6">
                <ChoiceGroup
                    v-model="form.category"
                    label="¿En qué categoría va?"
                    :options="categories"
                    :error="form.errors.category"
                />
                <ChoiceGroup
                    v-if="concepts.length"
                    v-model="form.concept"
                    label="¿Cuál?"
                    :options="concepts"
                    :error="form.errors.concept"
                />
                <ChoiceGroup
                    v-model="form.currency"
                    label="¿En qué moneda te cobran?"
                    :options="[
                        { value: 'MXN', label: 'Pesos' },
                        { value: 'USD', label: 'Dólares' },
                    ]"
                />
                <p v-if="s">Lo ya vencido y lo pagado no cambian.</p>
                <button v-if="s" type="button" class="link justify-self-start text-out" @click="dialog?.open()">
                    Dejar de recordarlo
                </button>
                <SaveBar label="Guardar pago" :processing="form.processing" :error="failure" />
            </div>
        </form>
        <ConfirmDialog
            ref="dialog"
            title="¿Dejar de recordar este pago?"
            action="Sí, quitar"
            @confirm="router.delete(`${base}/bills/${s!.id}`)"
        >
            Ya no habrá fechas nuevas. Lo pagado sigue en tu historial y lo vencido queda pendiente.
        </ConfirmDialog>
    </AppLayout>
</template>
