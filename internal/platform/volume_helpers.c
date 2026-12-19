#include "volume_helpers.h"

typedef long (__stdcall *FF_SetMasterScalarFn)(void *self, float level, const void *event_context);

long ff_set_master_volume_scalar(void *iface, float level) {
    if (!iface) {
        return (long)0x80004003L; /* E_POINTER */
    }
    void **vtbl = *(void ***)iface;
    FF_SetMasterScalarFn fn = (FF_SetMasterScalarFn)vtbl[7];
    return fn(iface, level, 0);
}
