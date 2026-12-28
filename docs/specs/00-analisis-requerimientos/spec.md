# Especificación del Modelo de Negocio — Transporte López

## 1. Propósito, Actor y Alcance del Dominio

### 1.1. Propósito Comercial
**Transporte López** desarrolla actividades comerciales de transporte de carga terrestre para empresas dadoras de carga (proveedores de viajes) hacia distintos destinatarios (clientes). Esta especificación define de manera completa las entidades, reglas operativas, alertas y cálculos económicos que rigen su modelo de negocio, sin abordar decisiones tecnológicas ni de implementación.

El dominio abarca:
- El seguimiento de **choferes** y el control de vencimientos de sus **exámenes psicotécnicos**.
- La administración de activos de transporte (**camiones** y **semirremolques**), el historial y vigencia de sus **revisiones técnicas** y **seguros**, y el registro de sus **mantenimientos**.
- La gestión de **empresas comerciales** (que pueden operar como proveedoras de viajes, clientes o ambos) junto con sus respectivas **plantas**.
- El control integral del **combustible**: cargas externas en **estaciones de servicio** y gestión de la **cisterna propia** de la empresa (compras de abastecimiento, control de capacidad y stock, auditoría del medidor surtidor y registro secuencial de despachos tanto para camiones de flota como para otros vehículos internos).
- El seguimiento del ciclo de vida de los **viajes** (en curso y finalizados), sus recursos asignados, ingresos y gastos directos.
- La determinación del indicador económico clave para la empresa: el **costo en bruto por kilometraje por mes de cada camión**.

### 1.2. Actor del Negocio
- **Administrador**: Es el único actor que opera y administra toda la información del negocio (registros maestros, documentación, mantenimientos, compras y planilla de despachos de cisterna, viajes, ajustes de kilometraje y consulta de costos por kilómetro).

### 1.3. Exclusiones Explícitas del Alcance Actual
Quedan explícitamente fuera del modelo de negocio actual:
- **Tarjeta RUTA**: No se gestiona ni controla en esta etapa para ningún vehículo.
- **Estados activo / inactivo de vehículos**: No se distinguen estados de alta/baja operativa o activo/inactivo en los camiones ni semirremolques.
- **Otros roles de personal**: Todos los empleados contemplados en el modelo son exclusivamente choferes.

---

## 2. Mapa Conceptual del Dominio

```mermaid
flowchart LR
    Chofer["Chofer"] -->|"posee historial y vigente"| Psicotecnico["Examen Psicotécnico"]
    Chofer -->|"conduce en"| Viaje["Viaje"]

    Camion["Camión"] -->|"se utiliza en"| Viaje
    Semirremolque["Semirremolque"] -->|"se utiliza en"| Viaje

    Camion -->|"posee historial y vigente"| TecnicaCamion["Revisión Técnica"]
    Camion -->|"posee historial y vigente"| SeguroCamion["Seguro"]
    Camion -->|"registra (con km)"| MantCamion["Mantenimiento"]

    Semirremolque -->|"posee historial y vigente"| TecnicaSemi["Revisión Técnica"]
    Semirremolque -->|"posee historial y vigente"| SeguroSemi["Seguro"]
    Semirremolque -->|"registra (sin km)"| MantSemi["Mantenimiento"]

    Empresa["Empresa Comercial (Proveedor y/o Cliente)"] -->|"posee una o más"| Planta["Planta"]
    Empresa -->|"otorga como proveedor"| Viaje
    Empresa -->|"recibe como cliente"| Viaje
    Planta -->|"origen o destino de"| Viaje

    Estacion["Estación de Servicio"] -->|"abastece en"| CargaExterna["Carga en Estación de Servicio"]
    CargaExterna -->|"integra gastos de"| Viaje

    Cisterna["Cisterna Propia"] -->|"incrementa stock con"| CompraCisterna["Compra / Ingreso de Combustible"]
    Cisterna -->|"descuenta stock en"| DespachoCisterna["Despacho de Cisterna (Medidor)"]
    DespachoCisterna -->|"destinado a"| Camion
    DespachoCisterna -->|"destinado a"| OtroVehiculo["Otro Vehículo (Uso Interno)"]
    DespachoCisterna -->|"se vincula (0 o 1) a"| Viaje
```

---

## 3. Conceptos y Entidades del Modelo de Negocio

### 3.1. Choferes y Exámenes Psicotécnicos

#### Chofer
Todos los empleados registrados en el negocio corresponden a choferes de transporte. De cada chofer se requiere conocer:
- **DNI**: Documento Nacional de Identidad (único por chofer).
- **CUIT**: Clave Única de Identificación Tributaria (única por chofer).
- **Nombre**.
- **Apellido**.
- **Domicilio**.
- **Número de teléfono**.
- **Fecha de nacimiento**.

#### Examen Psicotécnico
Cada chofer cuenta con el registro de sus exámenes psicotécnicos bajo las siguientes reglas:
- **Historial y examen vigente**: Se conserva el historial completo de todos los exámenes psicotécnicos realizados por el chofer a lo largo del tiempo, identificando como **vigente** al de fecha de realización más reciente.
- **Información por examen**:
  - **Fecha de realización**: Fecha en que el chofer efectuó el examen.
  - **Fecha de vencimiento**: Se determina siempre de manera fija exactamente **1 año** después de la fecha de realización.
- **Notificación preventiva**: Se debe alertar/notificar al administrador **30 días corridos antes** de que venza la validez del examen psicotécnico vigente, manteniendo visible la alerta si el examen ya se encuentra vencido.

---

### 3.2. Activos de Transporte: Camiones y Semirremolques

#### Datos comunes a todo vehículo de transporte
Tanto de los camiones como de los semirremolques se requiere:
- **Marca**.
- **Año**.
- **Patente** (única por vehículo).

#### Camión
Además de los datos comunes, cada camión registra:
- **Modelo**.
- **Número de chasis** (único por camión).
- **Kilometraje actual**:
  - Se actualiza **automáticamente** sumando los kilómetros realizados cada vez que un viaje asignado a ese camión pasa a estado **Finalizado** (o se carga directamente como finalizado).
  - Permite además **ajuste manual** por parte del administrador para corregir o alinear el valor con el odómetro real del camión.

#### Semirremolque
Además de los datos comunes, cada semirremolque registra:
- **Tipo de semirremolque**: Pertenece a un **catálogo extensible** que el administrador puede ampliar con nuevos tipos cuando el negocio lo requiera. Dicho catálogo incluye inicialmente:
  - `Tolva`
  - `Batea`
  - `Carretón`
  - `Semi`
- Los semirremolques **no registran kilometraje**.

---

### 3.3. Documentación Vehicular: Revisión Técnica y Seguro

Cada **Camión** y cada **Semirremolque** posee de forma individual su propia **Revisión Técnica** y su propio **Seguro**.
- **Historial de renovaciones**: En ambos documentos se conserva el historial completo de renovaciones anteriores del vehículo, identificando cuál es el registro **vigente** actual.
- **Aviso de renovación (30 días)**: Tanto para la revisión técnica vigente como para el seguro vigente de cada activo, el negocio requiere indicar o notificar al administrador **30 días corridos antes** de la fecha de vencimiento la necesidad de gestionar su renovación (manteniendo la alerta si la fecha de vencimiento ya fue superada).

#### Revisión Técnica
De cada revisión técnica se almacena:
- **Fecha de emisión**.
- **Fecha de vencimiento**.
- **Ubicación** (lugar o establecimiento donde se efectuó la revisión).

#### Seguro
De cada póliza o cobertura de seguro se almacena:
- **Fecha de emisión**.
- **Fecha de vencimiento**.
- **Pago** (importe abonado por el seguro).
- **Tipo de seguro**: Pertenece a un **catálogo extensible** administrado por el administrador (permitiendo definir nuevos tipos de cobertura).
- **Nombre de la aseguradora**.

---

### 3.4. Mantenimiento de Activos de Transporte

El seguimiento de mantenimientos alcanza tanto a **Camiones** como a **Semirremolques**:
- **En Camiones**: Se registra:
  - **Fecha** en que se realizó.
  - **Trabajos realizados** (detalle de las tareas efectuadas).
  - **Kilometraje** del camión al momento de realizarse el mantenimiento.
- **En Semirremolques**: Se registra:
  - **Fecha** en que se realizó.
  - **Trabajos realizados**.
  - *(No incluye kilometraje).*
- **Sin costo asociado**: El registro de mantenimiento es estrictamente técnico/operativo; no almacena costo monetario ni interviene en el cálculo mensual de costo por kilómetro.
- **Disponibilidad durante mantenimiento**: Un camión o semirremolque puede realizar viajes mientras se encuentre en mantenimiento (el mantenimiento no bloquea ni restringe su utilización en viajes).

---

### 3.5. Empresas Comerciales (Proveedores de Viajes y Clientes) y Plantas

#### Empresa Comercial
Representa a las organizaciones vinculadas a los viajes (por ejemplo, *Cementos Avellaneda*).
- **Dualidad de rol**: Una misma empresa registrada puede actuar como **Proveedor de viajes** (dador de carga que encarga y paga el viaje), como **Cliente** (receptor de la carga en destino), o cumplir **ambos roles comerciales** indistintamente según el viaje.
- **Información de cada Empresa Comercial**:
  - **Nombre o razón social**.
  - **CUIT** (único por empresa).
  - **Dirección**.
  - **Teléfono**.
  - **Correo electrónico**.

#### Planta
Cada empresa comercial tiene asociadas una o varias **Plantas** operativas desde donde parten o adonde llegan las cargas (por ejemplo, plantas en *San Luis* y en *Olavarría* para una misma empresa).
- **Información de cada Planta**:
  - **Nombre o identificador de la planta**.
  - **Dirección**.
  - **Localidad**.
  - **Provincia**.
  - **Empresa comercial a la que pertenece**.

---

### 3.6. Abastecimiento de Combustible y Apartado de Cisterna Propia

#### Catálogo de Estaciones de Servicio
Listado administrable de estaciones de servicio externas donde los camiones realizan cargas en ruta:
- **Nombre o bandera**.
- **Localidad o ubicación**.

#### Catálogo de Otros Vehículos
Listado simple administrable de otros vehículos o equipos de la empresa que utilizan combustible de la cisterna propia pero no realizan viajes comerciales de carga:
- **Nombre, descripción o tipo de vehículo**.
- **Patente** (opcional).

#### Cisterna Propia de Combustible
La empresa posee una cisterna propia de combustible equipada con un medidor surtidor que exhibe en cada extracción la **cantidad de litros despachados en el momento** y el **total general** (cuenta-litros histórico acumulado del surtidor, que siempre crece con cada extracción).

De la cisterna propia se administra:
- **Capacidad máxima en litros**: Límite físico de almacenamiento del tanque.
- **Stock disponible en litros**: Saldo actual resultante de sumar las compras/ingresos registrados y restar todos los despachos registrados.
- **Precio por litro de referencia**: Valor unitario vigente definido por el administrador para valorizar automáticamente los despachos de la cisterna.

#### Compras / Ingresos de Combustible a la Cisterna
Cada compra de combustible a granel destinada a recargar la cisterna incrementa el stock disponible en la cantidad de litros ingresados y registra:
- **Fecha** de ingreso/compra.
- **Cantidad de litros ingresados**.
- **Costo total** de la compra.
- **Proveedor de combustible** (quien abasteció el combustible a la cisterna).
- **Regla de capacidad máxima**: Si los litros ingresados sumados al stock disponible actual superan la **capacidad máxima en litros** de la cisterna, la operación **se bloquea** y no puede registrarse.

#### Apartado de Despachos de Cisterna (Reemplazo de Planilla en Papel)
Sustituye el cuaderno o planilla física al pie del surtidor. Rige bajo un **flujo secuencial estricto**: toda extracción de combustible de la cisterna propia —sea para un camión de flota o para otro vehículo interno— **debe registrarse obligatoriamente primero en este apartado**.

Cada despacho descuenta del stock disponible de la cisterna la cantidad de litros extraídos y almacena:
- **Fecha del despacho**.
- **Destinatario**: Puede ser un **Camión** de la flota o un **Otro Vehículo** del catálogo interno.
- **Cantidad de litros despachados** (lectura parcial extraída en ese momento).
- **Lectura del total general del medidor** (valor acumulado del cuenta-litros del surtidor tras la carga).
- **Costo total del despacho**: Se calcula automáticamente multiplicando los litros despachados por el **precio por litro de referencia** vigente de la cisterna al momento de la carga, permitiendo siempre al administrador **editar manualmente** ese costo en el despacho si fuera necesario.
- **Situación respecto a viajes (exclusivo cuando el destinatario es un Camión)**:
  - **Pendiente de asociar a viaje**: El despacho corresponde a actividad comercial del camión pero aún no fue vinculado a un viaje concreto.
  - **Asociado a un viaje**: El despacho ya fue seleccionado e imputado a un único viaje de ese mismo camión.
  - **Uso interno / taller (sin viaje)**: El camión consumió ese combustible para movimientos internos o traslados a mantenimiento, por lo que no corresponde asociarlo a ningún viaje comercial.

---

### 3.7. Viajes

Un **Viaje** representa la operación comercial mediante la cual un proveedor de viajes encomienda a Transporte López el traslado de una carga desde una planta de origen de dicho proveedor hasta una planta de destino de un cliente.

#### Ciclo de Vida del Viaje
Los viajes pueden registrarse mientras se están ejecutando o una vez concluidos, contemplando dos estados de negocio:

1. **Viaje En Curso ("mientras se hace")**
   Permite dar de alta el viaje al partir o durante su trayecto con los siguientes **datos iniciales obligatorios**:
   - **Camión** utilizado (obligatorio).
   - **Semirremolque** utilizado (obligatorio; todo viaje requiere camión y semirremolque).
   - **Chofer** asignado (obligatorio).
   - **Empresa Proveedora del viaje** y **Planta de origen** perteneciente a dicho proveedor (obligatorios).
   - **Empresa Cliente** y **Planta de destino** perteneciente a dicho cliente (obligatorios).
   - **Fecha de partida** (obligatoria).

   Mientras el viaje se encuentra **En curso**, el administrador puede incorporar cargas de combustible (tanto de estaciones de servicio como seleccionando despachos pendientes de la cisterna propia de ese camión) e ir completando progresivamente los demás datos del viaje.

2. **Viaje Finalizado ("cuando ya terminó")**
   Un viaje puede registrarse directamente como **Finalizado** o cerrarse desde el estado **En curso** cuando cuenta, además de los datos iniciales, con todos sus **datos de cierre**:
   - **Fecha de llegada** (debe ser igual o posterior a la fecha de partida).
   - **Kilómetros realizados** en el viaje (valor mayor a cero).
   - **Peso de la carga** transportada.
   - **Número de viaje** (identificador propio asignado por la empresa proveedora del viaje; **único para cada proveedor**).
   - **Pago del viaje** (importe que abona el proveedor por la realización del viaje).
   - **Costo total de los peajes** del viaje (cero cuando el trayecto no tuvo peajes).
   - **Cargas de combustible del viaje** (cero, una o múltiples cargas, según se hayan efectuado).

#### Cargas de Combustible dentro de un Viaje
En cada viaje pueden confluir cargas de combustible de dos orígenes distintos:
1. **Cargas en Estaciones de Servicio**: Se dan de alta directamente en el viaje indicando:
   - **Fecha de la carga**.
   - **Estación de servicio** (seleccionada del catálogo de estaciones de servicio).
   - **Cantidad de litros** cargados.
   - **Costo total** abonado.
2. **Despachos de Cisterna Propia vinculados al Viaje**:
   - Desde el viaje **no se crean extracciones nuevas de cisterna**; en su lugar, el administrador **selecciona uno o más despachos previamente registrados en el apartado de Despachos de Cisterna** para ese mismo camión que se encuentren en situación **Pendiente de asociar a viaje**.
   - Un despacho de cisterna solo puede vincularse como máximo a **un único viaje**, evitando cualquier duplicación de litros o costos. Al vincularse, sus litros y su costo total quedan reflejados como parte del combustible consumido en ese viaje.

---

## 4. Resumen de Reglas de Negocio, Validaciones y Alertas

### 4.1. Reglas Bloqueantes (Impiden completar la operación si no se cumplen)
1. **Capacidad máxima de Cisterna Propia**: Ninguna compra o ingreso de combustible a la cisterna puede hacer que el stock resultante supere la capacidad máxima en litros establecida para la cisterna.
2. **Secuencia obligatoria de Despachos de Cisterna**: Todo retiro de combustible de la cisterna debe existir primero en el apartado de Despachos de Cisterna antes de poder asociarse a un viaje.
3. **Exclusividad y correspondencia de Despacho de Cisterna en Viajes**: Un despacho de cisterna solo puede asociarse a un viaje cuyo camión coincida con el camión destinatario del despacho, y no puede estar asociado simultáneamente a dos viajes distintos ni estar marcado como uso interno/taller.
4. **Unicidad del Número de Viaje por Proveedor**: No pueden existir dos viajes de una misma empresa proveedora con el mismo número de viaje propio del proveedor.
5. **Integridad de Origen y Destino del Viaje**: La planta de origen debe pertenecer a la empresa indicada como proveedora del viaje, y la planta de destino debe pertenecer a la empresa indicada como cliente del viaje.
6. **Completitud para Finalizar un Viaje**: Un viaje no puede pasar a estado **Finalizado** sin contar con fecha de llegada (mayor o igual a fecha de partida), kilómetros realizados mayores a cero, peso de carga, número de viaje del proveedor, pago del viaje y costo total de peajes.
7. **Identificadores Únicos Maestros**: No se admiten duplicados en DNI ni CUIT de choferes, patente de camiones o semirremolques, número de chasis de camiones, ni CUIT de empresas comerciales.

### 4.2. Alertas Operativas No Bloqueantes (Notifican al administrador pero permiten operar)
1. **Vencimiento de Examen Psicotécnico (30 días)**: Notifica desde 30 días corridos antes de cumplirse 1 año de la fecha de realización del último examen del chofer, y alerta mientras continúe vencido. **No bloquea** asignar al chofer a viajes.
2. **Vencimiento de Revisión Técnica (30 días)**: Notifica desde 30 días corridos antes de la fecha de vencimiento de la revisión técnica vigente del camión o semirremolque, y alerta mientras continúe vencida. **No bloquea** asignar el vehículo a viajes.
3. **Vencimiento de Seguro (30 días)**: Notifica desde 30 días corridos antes de la fecha de vencimiento del seguro vigente del camión o semirremolque, y alerta mientras continúe vencido. **No bloquea** asignar el vehículo a viajes.
4. **Faltante de Stock Registrado en Cisterna**: Si al registrar un despacho en la cisterna los litros extraídos superan el stock disponible registrado en ese instante, se emite una alerta informativa (contemplando que falte cargar una factura de compra de combustible), pero **se permite registrar el despacho** dejando reflejado el saldo resultante.
5. **Discrepancia en el Medidor Acumulado de Cisterna**: Si en un despacho de cisterna la diferencia entre la lectura actual del `total general` del medidor y la lectura del `total general` del despacho inmediato anterior no coincide con los `litros despachados en el momento`, se emite una alerta de auditoría por posible extracción no anotada o error de lectura, **sin bloquear** el registro.

### 4.3. Flexibilidad Operativa Explícita
- **Viajes durante mantenimientos**: Un camión o semirremolque con mantenimientos registrados o en curso puede asignarse y realizar viajes sin restricción.
- **Simultaneidad de viajes**: No se bloquea que un mismo chofer, camión o semirremolque figure en más de un viaje en curso al mismo tiempo, permitiendo cargar viajes con total flexibilidad operativa o administrativa.

---

## 5. Indicador Clave: Costo en Bruto por Kilometraje Mensual por Camión

### 5.1. Definición de Negocio
Es prioritario para Transporte López conocer, para cada **Camión** y para cada **mes calendario (mes y año)**, su **costo en bruto por kilómetro recorrido**, entendido como el cociente entre los gastos directos de viaje del camión en ese mes y los kilómetros recorridos en dichos viajes.

### 5.2. Reglas de Inclusión e Imputación Mensual
1. **Estado del viaje**: Participan del cálculo **únicamente los viajes en estado Finalizado**. Los viajes que aún se encuentren **En curso** no se computan hasta que finalicen y cuenten con sus kilómetros y gastos completos.
2. **Mes de imputación**: Cada viaje finalizado se imputa íntegramente (tanto sus kilómetros como la totalidad de sus peajes y cargas de combustible asociadas) al **mes y año correspondientes a su fecha de partida**, incluso cuando su fecha de llegada o alguna de sus cargas ocurra en el mes siguiente.
3. **Rubros que integran los Gastos del Camión**:
   - Suma del **costo total de todas las cargas en estaciones de servicio** pertenecientes a los viajes finalizados del camión con partida en ese mes.
   - Suma del **costo total de todos los despachos de cisterna propia asociados** a los viajes finalizados del camión con partida en ese mes.
   - Suma del **costo total de los peajes** de los viajes finalizados del camión con partida en ese mes.
4. **Rubros excluidos del cálculo**:
   - No integran este indicador los pagos de seguros, revisiones técnicas ni mantenimientos.
   - No integran este indicador los despachos de cisterna destinados a **Otros Vehículos** ni los despachos a camiones marcados como **Uso interno / taller (sin viaje)**.
5. **Kilómetros computados del mes**:
   - Corresponde a la suma de los **kilómetros realizados** registrados en los viajes finalizados del camión con fecha de partida en ese mes. Los ajustes manuales sobre el kilometraje general del camión no suman ni restan kilómetros al cálculo mensual de este indicador.

### 5.3. Expresión de Cálculo

```text
Gastos directos del camión en el mes =
    Combustible en estaciones de servicio (de viajes finalizados con partida en el mes)
  + Combustible de despachos de cisterna vinculados (de viajes finalizados con partida en el mes)
  + Peajes (de viajes finalizados con partida en el mes)

Kilómetros del camión en el mes =
    Suma de kilómetros realizados (de viajes finalizados con partida en el mes)

Costo en bruto por kilómetro mensual del camión =
    Gastos directos del camión en el mes / Kilómetros del camión en el mes
```

### 5.4. Caso sin Kilómetros en el Período
Si para un mes y año determinados un camión no registra ningún viaje en estado **Finalizado** con fecha de partida en dicho mes (es decir, la suma de kilómetros del mes es igual a cero), no se realiza división por cero y el período se reporta para ese camión como **sin viajes finalizados / sin kilómetros registrados en el período** (cero gastos directos de viaje y cero kilómetros).
