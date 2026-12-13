// Plugin descriptor and factory for the NBT Evo HMI plugin loader.
// Adapted from iDriveDeck source/native/src/common/plugin_factory.h (MIT, see THIRD-PARTY-NOTICES.md),
// with the iDriveDeck accent wrapper removed.
#ifndef F20_PLUGIN_FACTORY_H
#define F20_PLUGIN_FACTORY_H

#include "bmw_list.h"

// The HMI looks up the exported symbol `pluginAppInfo` in each plugin library.
struct PluginAppInfo {
    unsigned abiVersion;
    const char* name;
    const char* vendor;
    unsigned interfaceVersion;
    bmw::PluginApp* (*create)(bmw::IDispatcher&, const char*, const bmw::Bundle&, const bmw::Bundle&);
    void (*destroy)(bmw::PluginApp*);
};

// Compile-time layout checks for the ARM target (sizes recovered from the head unit's framework).
#if defined(__arm__)
typedef char plugin_descriptor_size[(sizeof(PluginAppInfo)==24) ? 1 : -1];
typedef char plugin_base_size[(sizeof(bmw::PluginApp)==352) ? 1 : -1];
typedef char plugin_string_size[(sizeof(bmw::BasicString<char>)==4) ? 1 : -1];
#endif

template <class App>
static bmw::PluginApp* create_app(bmw::IDispatcher& dispatcher, const char* name,
                                  const bmw::Bundle& config, const bmw::Bundle& resources) {
    bmw::RHMIInterfaceVersion version = {1};
    return new App(dispatcher, bmw::BasicString<char>(name), 1u, 0u, version, config, resources);
}

static inline void destroy_app(bmw::PluginApp* app) { delete app; }

#endif
