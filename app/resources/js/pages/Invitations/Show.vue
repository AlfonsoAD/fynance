<script setup lang="ts">
import { Link, useForm, usePage } from '@inertiajs/vue3';
import { computed } from 'vue';
import TextField from '@/components/TextField.vue';
import GuestLayout from '@/layouts/GuestLayout.vue';
import { signOut } from '@/lib/push';
import type { Invitation, SharedProps } from '@/types';

const props = defineProps<{ invitation: Invitation | null; token?: string; wrongAccount?: boolean }>();
const page = usePage<SharedProps>();
const loggedIn = computed(() => page.props.user !== null);
const form = useForm({ name: '', password: '' });
const invitationError = computed(() => (form.errors as Record<string, string>).invitation);
const submit = () => form.post(`/invitations/${props.token}`);
</script>

<template>
    <GuestLayout :title="invitation ? `Únete a ${invitation.workspace_name}` : 'Invitación vencida'">
        <template v-if="!invitation">
            <p>Este enlace ya se usó o venció. Pide uno nuevo a quien te invitó.</p>
            <Link href="/" class="link mt-4">Ir al inicio</Link>
        </template>
        <template v-else-if="wrongAccount">
            <p>Esta invitación es para {{ invitation.email }}. Sal de tu cuenta y vuelve a abrir el enlace.</p>
            <button type="button" class="link mt-4" @click="signOut">Salir</button>
        </template>
        <form v-else class="grid gap-5" @submit.prevent="submit">
            <p>Verás el dinero y los gastos del hogar. Tu espacio personal es privado: nadie más lo ve.</p>
            <template v-if="!loggedIn">
                <p>Tu correo para entrar: <b>{{ invitation.email }}</b></p>
                <TextField
                    v-model="form.name"
                    label="¿Cómo te llamas?"
                    autocomplete="given-name"
                    maxlength="60"
                    required
                    :error="form.errors.name"
                />
                <TextField
                    v-model="form.password"
                    label="Crea una contraseña"
                    type="password"
                    autocomplete="new-password"
                    minlength="10"
                    required
                    hint="Al menos 10 caracteres."
                    :error="form.errors.password"
                />
            </template>
            <p v-if="invitationError" role="alert" class="font-semibold text-out">{{ invitationError }}</p>
            <button class="btn-primary" :disabled="form.processing">
                {{ form.processing ? 'Un momento…' : 'Unirme' }}
            </button>
        </form>
    </GuestLayout>
</template>
