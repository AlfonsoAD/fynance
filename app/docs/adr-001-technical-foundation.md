# ADR 001. Base técnica

Fecha: 24 de diciembre de 2026. Estado: aceptada, con pendientes.

**Decisión:** Laravel Go con Inertia, Vue 3 y PostgreSQL. El diario contable usa SQL directo dentro de `db.Transaction`.

## Versiones
Laravel Go 0.5.0 (beta), CLI 0.5.5, Go 1.27.5, Node 26.13.0, Vue 3.5.48, @inertiajs/vue3 3.12.0, PostgreSQL 18 (`postgres:18-alpine`). No actualizar sin correr todas las pruebas: antes de la 1.0 puede haber cambios incompatibles.

## Comprobado
| Criterio | Evidencia |
|---|---|
| Decimales exactos, hasta 18 enteros | `TestExactDecimals` |
| Tarjeta sin duplicar gasto | `TestCardPurchaseAndPaymentCountOnce` |
| 12 envíos simultáneos con la misma clave, una publicación | `TestConcurrentDuplicatesPostOnce` |
| Si falla la segunda mitad, no queda nada | `TestSecondMovementFailureRollsBackAll` |
| 40 traspasos cruzados sin interbloqueo | `TestConcurrentOpposingTransfers` |
| Aislamiento entre espacios | `TestWorkspaceIsolation` |
| PostgreSQL rechaza desbalances y cambios a lo publicado | `TestPostgresGuardsJournalFromDirectSQL` |
| Entrar y salir | `TestSessionLifecycle`; en navegador, también reinicio del servidor y rechazo (403) de un envío desde otro sitio |

## Pendiente
- PWA y avisos en iPhone y Android reales con HTTPS.
- Despliegue en Railway, proveedor de correo y destino externo de respaldos.
- Importación supervisada del histórico, si se decide no empezar con un corte limpio.

## Desarrollo
Base de datos: contenedor `fynance-pg` en `127.0.0.1:5442`, volumen `fynance-pg18`. Pruebas: `go test ./...` y, en navegador, `npm run test:browser` (base `fynance_browser`). App: `laravel dev`.

## Cambio al modelo de datos
Una categoría es una cuenta de ingreso o gasto con `subtype = 'category'`; no hay tabla `categories`. Así el nombre vive en un solo lugar. Las aportaciones usan `subtype = 'contribution'` y no se editan desde la interfaz.

## Correcciones y anulaciones
Un movimiento registrado no se edita. Corregir crea una reversa con la fecha original y un reemplazo en la misma transacción; anular crea solo la reversa. El historial oculta la versión reemplazada, que sigue accesible desde el detalle. Una transferencia hacia una tarjeta se guarda como `card_payment` y no cuenta como gasto.

## Tarjetas de crédito
`card_settings` guarda el día de corte y los días para pagar; el límite se calcula sumando días, porque «20 días después» no cae siempre en el mismo día del mes. Las compras del día de corte entran en ese corte. El pago para no generar intereses se deriva del libro hasta el corte menos los pagos posteriores, y `card_statements` guarda el monto del banco cuando una persona lo confirma, que tiene prioridad. Si la tarjeta se dio de alta después del corte, el monto es desconocido, nunca cero. No se modelan meses sin intereses, límite de crédito ni pago mínimo.

## Presupuesto y devoluciones
Una devolución es `refund`: carga la cuenta y abona la categoría de gasto, así que baja el gasto neto y el presupuesto usado. Guardar un presupuesto reemplaza todos los límites del mes; los meses pasados no se editan. Categoría sin límite no es lo mismo que límite cero.

## Contraseñas
La recuperación usa los enlaces del framework (un solo uso, 60 minutos) y se envía en segundo plano desde el mismo servidor, sin worker, para que el tiempo de respuesta no revele si la cuenta existe. Si el envío falla, hay que esperar un minuto para pedir otro. El framework solo trae Resend y SES; mientras `MAIL_MAILER=log`, el enlace se escribe en el registro, por lo que producción debe configurar un proveedor.

## Verificación en dos pasos
Es opcional para cada persona. Usa códigos TOTP (RFC 6238), escritos con la biblioteca de Go porque el framework no los trae; `rsc.io/qr` solo dibuja el QR en el servidor, así que la clave no pasa por terceros. Un código sirve una sola vez y se acepta un paso de 30 segundos de diferencia. La clave va cifrada con `APP_KEY` y los ocho códigos de respaldo se guardan como huella.

La contraseña correcta solo deja en la sesión quién falta por confirmar, durante 10 minutos, y no da acceso a nada. Los intentos de código se limitan por persona, no por dirección. Activarla, desactivarla o crear códigos nuevos pide la contraseña, y activarla cierra las demás sesiones. «Mantener mi sesión» evita pedir el código en ese equipo. Cambiar la contraseña por correo no quita el segundo paso.

## Aportaciones
El acuerdo se versiona: cambiarlo cierra el anterior y no toca las cuotas pasadas ni lo aportado. Las cuotas se generan al consultar, 35 días por adelantado, sin worker. Aportar publica dos movimientos en una sola transacción (sale del espacio personal, entra al fondo) y se aplica a la cuota más antigua; lo que sobra queda a favor. Quien administra puede registrar lo recibido, y eso nunca toca el espacio personal de nadie. El hogar no ve de qué cuenta salió el dinero. Una aportación solo se anula desde Aportaciones, para revertir ambos lados. Al salir alguien se cancelan sus cuotas desde ese día; si vuelve, retoma las del acuerdo vigente a partir de su regreso. Orden de bloqueo: acuerdo, integrantes, cuentas.

## Próximos pagos
Un pago programado es un recordatorio: no mueve dinero hasta que alguien lo paga o lo vincula a un gasto ya registrado. Las fechas se generan al consultar, 30 días por adelantado. Cambiar un pago no toca lo vencido ni lo pagado. Lo pagado se mide en la moneda del compromiso: los pesos de un pago en dólares son los que salieron de verdad, sin tipo de cambio supuesto. Si se corrige o anula el gasto, el vínculo lo sigue. Orden de bloqueo: fecha programada y después cuentas.

## Detalle del presupuesto
Un detalle (`concepts`) es una parte de una categoría, como una suscripción, y conserva su identidad al renombrarlo. El límite de una categoría detallada es la suma de sus renglones. Un gasto sin detalle cuenta en la categoría y aparece como «Sin detalle».

## Recomendaciones
Son reglas fijas, sin IA, que se calculan al abrir Inicio; no se guardan. Se muestran hasta tres, de la más urgente a la menos: pagos que no se cubren, límites superados, pagos que no caben en su límite, dinero comprometido, ritmo y gasto fuera de lo normal. Lo comprometido suma pagos programados y tarjetas a 15 días; los pagos en dólares no se suman, porque no se conoce su costo en pesos, y se avisa.

El ritmo y el promedio no cuentan pagos programados, intereses de deudas ni compras de una meta, porque ya estaban previstos. El promedio solo aplica a categorías sin límite y con gasto en cada uno de los tres meses anteriores. Al registrar un gasto se avisa si supera el límite, pero nunca se impide guardarlo. En Familia solo se usan datos del hogar.

## Metas
Apartar no mueve dinero ni toca el diario: `goal_entries` anota cuánto de cada cuenta está comprometido, y los saldos se derivan en vistas. En una meta familiar cada quien aparta desde sus cuentas; el hogar ve quién y cuánto, no la cuenta. Al salir alguien de la familia, lo suyo deja de contar. Cerrar una meta libera lo que quede.

Un gasto, una devolución o un traspaso puede ligarse a una meta, y corregirlo o anularlo ajusta lo apartado. Una compra con tarjeta sigue apartada para pagar esa tarjeta: los pagos cubren primero los cargos más viejos, así que la parte pendiente se deriva de la deuda y no se guarda. Una devolución a la tarjeta solo regresa a la meta lo que aún se debía; el resto es saldo a favor en la tarjeta. No se puede anular una compra con una devolución ligada, ni deshacer dinero que la meta ya usó. Orden de bloqueo: fecha programada, metas, cuentas.

## Deudas y préstamos
El saldo de una deuda se deriva en su propia moneda: capital inicial menos el capital pagado (`debt_balances`). Su cuenta en el diario solo registra los pesos que se movieron, así que en una deuda en dólares esa cuenta no es su valor en pesos y no debe sumarse al patrimonio. Un pago publica hasta dos movimientos en una transacción: capital, que no es gasto, e intereses, que sí. El tipo de cambio es el que resulta de lo pagado.

Si no se conocen los intereses, el pago queda sin separar y el saldo no baja; separarlos después crea reversas y reemplazos. Lo prestado funciona al revés, con una cuenta por cobrar. La cuota es un pago programado con `debt_id`: solo se paga y se edita desde la deuda, y se oculta cuando la deuda llega a cero. Orden de bloqueo: deuda, fecha programada, metas, cuentas. No se modelan intereses que se suman al capital, tablas de amortización ni disposiciones nuevas sobre la misma deuda.

## Quehaceres
Solo existen en el espacio familiar y no se ligan con dinero. Una tarea se repite y cada fecha es un turno (`chore_turns`). Los turnos se generan al consultar, 14 días por adelantado, sin worker; `generated_until` y `next_position` recuerdan hasta dónde y a quién le sigue. Un turno sin persona es para quien pueda. Quien administra crea, edita y asigna; los demás marcan, toman turnos libres y piden cambios de los suyos, que solo cambian cuando la otra persona acepta.

Cualquiera puede marcar un turno y el esfuerzo cuenta para quien lo hizo, no para quien le tocaba. El esfuerzo se copia al turno, así que editar la tarea no cambia lo pasado. Cambiar las fechas o las personas vuelve a repartir los turnos pendientes desde hoy, incluidos los que se habían cedido. Un turno atrasado deja de mostrarse cuando llega el siguiente de la misma tarea. Al salir alguien de la familia, sus turnos pendientes quedan para quien pueda. Orden de bloqueo: tarea y después turno.

## Avisos
Son notificaciones web (Web Push) cifradas para cada equipo; `webpush-go` hace el cifrado. Hay dos: un resumen diario con lo que vence hoy o mañana y los quehaceres propios, y el aviso inmediato cuando alguien pide un cambio de turno. Nunca llevan montos, porque se ven con el teléfono bloqueado. Los servicios de Google, Apple y Mozilla los entregan sin poder leerlos.

El resumen lo envía el propio servidor con un tick cada 5 minutos, de 8:00 a 20:59 hora de Matamoros, así que no hace falta un programador aparte. `reminded_on` se marca antes de enviar para no repetir, y se libera si ningún equipo lo recibió. La dirección de cada equipo la da el navegador, por eso solo se aceptan servicios conocidos. Salir, cambiar la contraseña o activar la verificación en dos pasos quita los equipos; el que sigue en uso se vuelve a registrar al abrir la app.

## Revisión de saldos y exportación
Revisar compara el saldo real con el del libro a una fecha. Una diferencia exige motivo y genera un movimiento `adjustment` contra patrimonio, así que no cuenta como gasto ni ingreso. Si el saldo cambió mientras se revisaba, se rechaza. El CSV incluye todas las versiones con su estado; las vigentes suman los saldos.

## PWA
El service worker guarda solo `/build/assets/` y `offline.html`. Las páginas llevan `Cache-Control: no-store` y nunca se guardan. Sin conexión no se puede registrar nada.

## Producción
`compose.yaml` separa dos usuarios de base de datos: el dueño migra y respalda; la app solo lee y escribe filas, así que no puede vaciar el diario ni quitar sus candados. Los respaldos se cifran con una llave pública; la privada no vive en el servidor. No hay worker: el correo sale en segundo plano desde el servidor y las cuotas y vencimientos se generan al consultar. Probado en local con datos sintéticos: arranque, CSP, cookie `Secure`, respaldo y restauración con la misma huella. Ver `operations.md`.

El destino es Railway, que no usa Compose. Por eso PostgreSQL es una imagen propia con la versión 18 fijada (el esquema usa `uuidv7()`) y el rol limitado incluido, y las migraciones son un servicio aparte: el comando previo al despliegue compartiría la contraseña del dueño con la app. `/ready` se responde antes de revisar el dominio, porque Railway llama con uno suyo, y falla mientras falten migraciones. Ensayado en local con las mismas imágenes; aún no en Railway.
