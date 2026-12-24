<script setup lang="ts">
import { useForm } from '@inertiajs/vue3';
import { computed } from 'vue';
import ChoiceGroup from '@/components/ChoiceGroup.vue';
import EditableRow from '@/components/EditableRow.vue';
import TextField from '@/components/TextField.vue';
import AppLayout from '@/layouts/AppLayout.vue';
import type { Category, Workspace } from '@/types';

const props = defineProps<{ workspace: Workspace; categories: Category[]; canManage: boolean }>();
const groups = computed(() => [
    { title: 'Gastos', items: props.categories.filter((c) => c.direction === 'expense') },
    { title: 'Ingresos', items: props.categories.filter((c) => c.direction === 'income') },
]);
const directions = [
    { value: 'expense', label: 'Gasto' },
    { value: 'income', label: 'Ingreso' },
];
const form = useForm({ name: '', direction: 'expense' });
const submit = () =>
    form.post(`/w/${props.workspace.id}/categories`, { preserveScroll: true, onSuccess: () => form.reset('name') });
</script>

<template>
    <AppLayout title="Categorías" :workspace="workspace" section="more" :back="`/w/${workspace.id}/more`">
        <div class="columns">
            <div>
                <section v-for="group in groups" :key="group.title" class="pt-7">
                    <h2 class="section-title">{{ group.title }}</h2>
                    <ul v-if="group.items.length">
                        <EditableRow
                            v-for="category in group.items"
                            :key="category.id"
                            :name="category.name"
                            :url="`/w/${workspace.id}/categories/${category.id}`"
                            :can-manage="canManage"
                            archive-note="Ya no podrás elegirla. Lo que registraste con ella se conserva."
                        />
                    </ul>
                    <p v-else class="pt-3">No hay categorías aquí.</p>
                </section>
            </div>
            <section v-if="canManage" class="pt-9 md:pt-7">
                <h2 class="section-title">Agregar una categoría</h2>
                <form class="mt-5 grid gap-6" @submit.prevent="submit">
                    <ChoiceGroup
                        v-model="form.direction"
                        label="¿Para qué es?"
                        :options="directions"
                        :error="form.errors.direction"
                    />
                    <TextField v-model="form.name" label="Nombre" maxlength="60" required :error="form.errors.name" />
                    <button class="btn-primary" :disabled="form.processing">
                        {{ form.processing ? 'Guardando…' : 'Agregar categoría' }}
                    </button>
                </form>
            </section>
        </div>
    </AppLayout>
</template>
