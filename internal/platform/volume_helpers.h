#ifndef FOCUSFLOW_VOLUME_HELPERS_H
#define FOCUSFLOW_VOLUME_HELPERS_H

/* Calls IAudioEndpointVolume::SetMasterVolumeLevelScalar (vtable index 7).
 * A C helper is required because the level is passed in an XMM register,
 * which syscall.SyscallN cannot express. */
long ff_set_master_volume_scalar(void *iface, float level);

#endif
