<script setup lang="ts">
import { router, useForm } from '@inertiajs/vue3';
import { computed, ref } from 'vue';
import ChoiceGroup from '@/components/ChoiceGroup.vue';
import ConfirmDialog from '@/components/ConfirmDialog.vue';
import MultiChoice from '@/components/MultiChoice.vue';
import SaveBar from '@/components/SaveBar.vue';
import TextField from '@/components/TextField.vue';
import AppLayout from '@/layouts/AppLayout.vue';
import { efforts, frequencies, weekdays } from '@/lib/chores';
import type { Chore, Member, Workspace } from '@/types';

const props = defineProps<{
    workspace: Workspace;
    chore: Chore | null;
    members: Member[];
    today: string;
    newId: string;
}>();

const base = `/w/${props.workspace.id}/chores`;
const c = props.chore;
const url = c ? `${base}/${c.id}` : base;
const people = props.members.map((m) => ({ value: m.id, label: m.name }));
const assignments = [
    ...(people.length > 1 || c?.assignment === 'rotation' ? [{ value: 'rotation', label: 'Por turnos' }] : []),
    { value: 'fixed', label: 'Siempre la misma persona' },
    { value: 'anyone', label: 'Quien pueda' },
];
const form = useForm({
    id: c?.id ?? props.newId,
    name: c?.name ?? '',
    effort: String(c?.effort ?? 1),
    frequency: c?.frequency ?? 'daily',
    days: c?.days ?? [],
    starts_on: c?.starts_on ?? props.today,
    assignment: c?.assignment ?? assignments[0]!.value,
});
const person = ref(c?.assignment === 'fixed' ? (c.members[0]?.id ?? '') : '');
const rotation = ref(c?.assignment === 'rotation' ? c.members.map((m) => m.id) : people.map((p) => p.value));
const order = computed(() => rotation.value.map((id) => people.find((p) => p.value === id)?.label).join(', '));
const membersError = computed(() => (form.errors as Record<string, string>).members);
const dialog = ref<InstanceType<typeof ConfirmDialog>>();

form.transform((data) => ({
    ...data,
    effort: Number(data.effort),
    days: data.frequency === 'weekdays' ? data.days : [],
    members:
        data.assignment === 'rotation'
            ? rotation.value
            : data.assignment === 'fixed' && person.value
              ? [person.value]
              : [],
}));

const submit = () => (c ? form.put(url) : form.post(url));
</script>

<template>
    <AppLayout :title="c ? 'Editar tarea' : 'Nueva tarea'" :workspace="workspace" section="chores" :back="base" focused>
        <form class="columns" @submit.prevent="submit">
            <div class="grid content-start gap-6 pt-6">
                <TextField
                    v-model="form.name"
                    label="¿Qué hay que hacer?"
                    maxlength="60"
                    required
                    placeholder="Lavar los trastes"
                    :error="form.errors.name"
                />
                <ChoiceGroup
                    v-model="form.frequency"
                    label="¿Cada cuándo?"
                    :options="frequencies"
                    :error="form.errors.frequency"
                />
                <MultiChoice
                    v-if="form.frequency === 'weekdays'"
                    v-model="form.days"
                    label="¿Qué días?"
                    :options="weekdays"
                    :error="form.errors.days"
                />
                <TextField
                    v-model="form.starts_on"
                    label="Desde"
                    type="date"
                    :min="c && c.starts_on < today ? undefined : today"
                    required
                    :hint="
                        ['weekly', 'biweekly', 'monthly'].includes(form.frequency)
                            ? 'Se repite a partir de este día.'
                            : undefined
                    "
                    :error="form.errors.starts_on"
                />
            </div>
            <div class="mt-6 grid content-start gap-6 max-md:pb-6">
                <ChoiceGroup
                    v-model="form.assignment"
                    label="¿Quién la hace?"
                    :options="assignments"
                    :error="form.assignment === 'anyone' ? membersError : undefined"
                />
                <MultiChoice
                    v-if="form.assignment === 'rotation'"
                    v-model="rotation"
                    label="¿Quiénes se turnan?"
                    :options="people"
                    :hint="
                        rotation.length > 1
                            ? `Orden: ${order}. Para cambiarlo, desmarca y vuelve a marcar.`
                            : 'Elige al menos dos personas.'
                    "
                    :error="membersError"
                />
                <ChoiceGroup
                    v-if="form.assignment === 'fixed'"
                    v-model="person"
                    label="¿Quién?"
                    :options="people"
                    :error="membersError"
                />
                <ChoiceGroup
                    v-model="form.effort"
                    label="¿Cuánto esfuerzo lleva?"
                    :options="efforts"
                    :error="form.errors.effort"
                />
                <p v-if="c" class="text-[15px] text-muted">
                    Si cambias los días o las personas, los turnos pendientes se reparten de nuevo desde hoy.
                </p>
                <button v-if="c" type="button" class="link justify-self-start text-out" @click="dialog?.open()">
                    Quitar esta tarea
                </button>
                <SaveBar label="Guardar tarea" :processing="form.processing" />
            </div>
        </form>
        <ConfirmDialog ref="dialog" title="¿Quitar esta tarea?" action="Sí, quitar" @confirm="router.delete(url)">
            Ya no habrá más turnos. Lo que cada quien ya hizo sigue contando en el reparto.
        </ConfirmDialog>
    </AppLayout>
</template>
