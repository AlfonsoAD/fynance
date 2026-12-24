<script setup lang="ts">
import { router, useForm } from '@inertiajs/vue3';
import { ref } from 'vue';
import AmountField from '@/components/AmountField.vue';
import ConfirmDialog from '@/components/ConfirmDialog.vue';
import SaveBar from '@/components/SaveBar.vue';
import TextField from '@/components/TextField.vue';
import AppLayout from '@/layouts/AppLayout.vue';
import { editableAmount, useMoneyForm } from '@/lib/moneyForm';
import type { Goal, Workspace } from '@/types';

const props = defineProps<{ workspace: Workspace; goal: Goal | null; today: string; newId: string }>();

const base = `/w/${props.workspace.id}/goals`;
const g = props.goal;
const url = g ? `${base}/${g.id}` : base;
const isFamily = props.workspace.kind === 'family';
const form = useForm({ id: g?.id ?? props.newId, name: g?.name ?? '', amount: '', target_on: g?.target_on ?? '' });
const { amount, failure, send } = useMoneyForm(form, editableAmount(g?.target));
const amountField = ref<InstanceType<typeof AmountField>>();
const dialog = ref<InstanceType<typeof ConfirmDialog>>();
form.transform((data) => ({ ...data, target_on: data.target_on || null }));

function submit() {
    if (!send(g ? 'put' : 'post', url)) amountField.value?.focus();
}
</script>

<template>
    <AppLayout
        :title="g ? 'Editar meta' : isFamily ? 'Meta de la familia' : 'Meta personal'"
        :workspace="workspace"
        section="home"
        :back="url"
        focused
    >
        <template #hero>
            <AmountField
                ref="amountField"
                v-model="amount"
                form="goal"
                :label="isFamily ? '¿Cuánto quieren juntar?' : '¿Cuánto quieres juntar?'"
                :error="form.errors.amount"
            />
        </template>
        <form id="goal" class="grid max-w-[560px] gap-6 pt-6" @submit.prevent="submit">
            <TextField
                v-model="form.name"
                label="¿Para qué?"
                maxlength="60"
                required
                placeholder="Vacaciones"
                :error="form.errors.name"
            />
            <TextField
                v-model="form.target_on"
                label="¿Para cuándo? (si quieres)"
                type="date"
                :min="g?.target_on && g.target_on < today ? undefined : today"
                hint="Con una fecha te decimos cuánto apartar."
                :error="form.errors.target_on"
            />
            <button v-if="g" type="button" class="link justify-self-start text-out" @click="dialog?.open()">
                Cerrar esta meta
            </button>
            <SaveBar label="Guardar meta" :processing="form.processing" :error="failure" />
        </form>
        <ConfirmDialog ref="dialog" title="¿Cerrar esta meta?" action="Sí, cerrar" @confirm="router.delete(url)">
            Lo que siga apartado queda libre en su cuenta. La meta y sus gastos se pueden consultar después, pero no se
            puede volver a abrir.
        </ConfirmDialog>
    </AppLayout>
</template>
