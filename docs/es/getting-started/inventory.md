# Fuente de inventario y regla de asignación

## Cómo añadir una fuente de inventario

Cree un archivo CSV en el servidor NetConfig o dentro de su contenedor. Por ejemplo:

```csv
external_id,hostname,address,vendor,model
chr-lab,Lab MikroTik CHR,192.0.2.10,MikroTik,CHR
```

La dirección `192.0.2.10` es solo para documentación. Sustitúyala por la dirección de su dispositivo de prueba. NetConfig debe poder leer el archivo.

Abra **Sources → Add source**. Introduzca `lab-inventory` en **ID**, `Lab inventory` en **Name**, seleccione **CSV file** en **Type** e indique la ruta del archivo en el servidor. En la pestaña **Field mapping**, asigne **External ID**, **Device name**, **IP address**, **Vendor** y **Model** a los nombres de las columnas CSV.

![Asignación de campos de la fuente CSV](../../images/source-device.png)

En la pestaña **Schedule**, deje activadas **Enable new devices** y **Enable returning devices**. Seleccione **Save** y después **Preview**. La vista previa guarda y sincroniza la fuente y abre el inventario importado. Corrija cualquier error de columnas o permisos antes de continuar.

## Cómo añadir una regla de asignación

Abra **Assignment rules → Add** y complete los campos:

- **Rule ID**: `lab-mikrotik`;
- **Scope**: `Lab inventory`;
- **Vendor from source**: `MikroTik`;
- **Comma-separated models**: déjelo vacío para cualquier modelo o introduzca `CHR`;
- **Polling command profile**: `mikrotik-routeros`;
- **Credential group**: `Lab devices`.

Conserve **SSH** y el puerto `22` en **Connection methods**. Guarde la regla y sincronice de nuevo la fuente para aplicar la asignación.

![Regla de conexión de MikroTik mediante SSH](../../images/assignment-rule.png)

Las reglas con valores de prioridad menores se comprueban primero. Se aplica la primera regla coincidente. Seleccione **SSH via jump host** solo después de configurar un servidor intermedio.

En la interfaz web actual, las conexiones SSH se crean sin comprobación de la clave de host. Esto es aceptable para el entorno aislado descrito aquí, pero no confirma la autenticidad del dispositivo. Las limitaciones y recomendaciones se describen en [Seguridad](../security.md).
