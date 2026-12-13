// F20 Tools: one iDrive 6 page (My Vehicle > F20 Tools) modeled on the owner's reference photo.
//
//   SCREEN EFFECTS   Snow / Rain / Meteor shower: animated particles over every iDrive menu.
//                    One effect at a time: choosing one switches the others off; choosing the active one
//                    turns it off. The effect keeps running after leaving the page, until turned off or
//                    iDrive restarts. Drawn by src/effects/snow.c (f20-effects-qnx) on its own surface.
//   CAR              Restart iDrive: asks first (press twice within 5 s), then runs f20-restart-qnx.
//                    Leaving the page (or iDrive closing the plugin) cancels a pending confirmation.
//                    Car picture: not built yet (it rewrites system files, so it gets its own safety work).
//
// Build stages: v0.1 has only Restart iDrive. Build with -DF20_WITH_EFFECTS (and generate the page with
// --with-effects) to add the screen-effect tiles once Restart has been proven on the car.
//
// IDs match manifests/F20Tools.xml (tools/make_f20tools.py):
//   actions 21 snow, 22 rain, 23 meteor, 31 car picture, 32 restart
//   text models 50..54 tile status (snow, rain, meteor, picture, restart), 55 footer note
//   image models 60..62 tile art (off / on) for the three effects
//
// No integer division in this file: GCC 4.4.2 turns it into helpers the head unit's libc lacks.
#include "plugin_factory.h"
#include "f20_spawn.h"
#include <string.h>

#ifndef F20_PLUGIN_DIR
#define F20_PLUGIN_DIR "/var/opt/hmi/data/ID5/Plugins/F20Tools"
#endif

namespace {
const char kEffects[] = F20_PLUGIN_DIR "/f20-effects-qnx";
const char kRestart[] = F20_PLUGIN_DIR "/f20-restart-qnx";
const char kLog[] = "/dev/shmem/f20-tools.log";
const char* const kModeArg[] = {"snow", "rain", "meteor"};

enum Effect { kSnow = 0, kRain = 1, kMeteor = 2, kEffectCount = 3, kNone = -1 };
const unsigned kActionEffect[kEffectCount] = {21u, 22u, 23u};
const unsigned kActionPicture = 31u, kActionRestart = 32u;
const unsigned kState = 100u, kVisibilityEvent = 11u;  // the F20 Tools page; event 11 = shown / hidden
const unsigned kModelStatus = 50u;           // + effect index; 53 picture, 54 restart
const unsigned kModelPicture = 53u, kModelRestart = 54u, kModelNote = 55u;
const unsigned kModelArt = 60u;              // + effect index
const unsigned kArtOff = 59110u, kArtOn = 59111u;

const unsigned kTimerMessage = 0x40000003u;
const unsigned kTick = 0x46325454u;          // "F2TT" worker watch, every 100 ms while a helper runs
const unsigned kDisarm = 0x46325444u;        // "F2TD" restart confirmation window ended
const unsigned kConfirmMs = 5000u;
}

class F20Tools : public bmw::PluginApp {
    pid_t effectPid_;
    int running_;      // effect the worker was started with
    int wanted_;       // effect the owner chose last (kNone = off); what the tiles show
    bool stopping_;
    pid_t restartPid_;
    bool restartArmed_;
    unsigned armGeneration_;
    bool tickPending_;

    void text(unsigned model, const char* value) { updateModel(model, bmw::BasicString<char>(value)); }

    void postKey(unsigned key, unsigned word, unsigned delay) {
        bmw::Parcel data;
        data.writeUInt32(key);
        data.writeUInt32(word);
        PluginApp::post(bmw::Message(kTimerMessage, data), delay);
    }

    void schedule() {
        if (tickPending_) return;
        tickPending_ = true;
        postKey(kTick, 0, 100u);
    }

    void showEffects() {
#ifndef F20_WITH_EFFECTS
        return;
#endif
        for (int e = 0; e < kEffectCount; ++e) {
            const bool on = wanted_ == e;
            text(kModelStatus + e, on ? "On" : "Off");
            updateModel(kModelArt + e, bmw::ImageID(on ? kArtOn : kArtOff));
        }
    }

    void startEffect(int e) {
        const char* args[] = {kEffects, "--mode", kModeArg[e], "--force", "--surface", "1446", 0};
        effectPid_ = f20_spawn(args, kLog);
        running_ = e;
        stopping_ = false;
        if (effectPid_ > 0) schedule();
        else {
            wanted_ = kNone;
            text(kModelNote, "The effect could not start");
        }
    }

    void stopEffect() {
        if (effectPid_ > 0 && !stopping_) {
            stopping_ = true;
            f20_stop(effectPid_);
            schedule();
        }
    }

    void choose(int e) {
        wanted_ = (wanted_ == e) ? kNone : e;   // same tile again = off
        if (effectPid_ <= 0) {
            if (wanted_ != kNone) startEffect(wanted_);
        } else if (wanted_ != running_ || stopping_) {
            stopEffect();                       // the tick starts wanted_ once the old one is gone
        }
        text(kModelNote, "One effect at a time: choosing one switches the other off.");
        showEffects();
    }

    bool snow(const bmw::Parcel&) { choose(kSnow); return true; }
    bool rain(const bmw::Parcel&) { choose(kRain); return true; }
    bool meteor(const bmw::Parcel&) { choose(kMeteor); return true; }

    bool picture(const bmw::Parcel&) {
        text(kModelPicture, "Coming in a later version");
        return true;
    }

    void disarm() {
        if (!restartArmed_) return;
        restartArmed_ = false;
        ++armGeneration_;               // the pending 5 s timer now does nothing
        text(kModelRestart, "asks first");
    }

    bool visibility(const bmw::Parcel& event) {
        bool shown;
        if (event.readBool(shown) && !shown) disarm();
        return true;
    }

    bool restart(const bmw::Parcel&) {
        if (restartPid_ > 0) return true;
        if (!restartArmed_) {
            restartArmed_ = true;
            ++armGeneration_;
            text(kModelRestart, "Press again to restart");
            postKey(kDisarm, armGeneration_, kConfirmMs);
            return true;
        }
        restartArmed_ = false;
        ++armGeneration_;
        const char* args[] = {kRestart, 0};
        restartPid_ = f20_spawn(args, kLog);
        text(kModelRestart, restartPid_ > 0 ? "Restarting iDrive..." : "Could not start the restart");
        if (restartPid_ > 0) schedule();
        return true;
    }

public:
    F20Tools(bmw::IDispatcher& d, bmw::BasicString<char> name, unsigned major, unsigned minor,
             bmw::RHMIInterfaceVersion version, const bmw::Bundle& cfg, const bmw::Bundle& res)
        : PluginApp(d, name, major, minor, version, cfg, res), effectPid_(-1), running_(kNone), wanted_(kNone),
          stopping_(false), restartPid_(-1), restartArmed_(false), armGeneration_(0), tickPending_(false) {}

    virtual ~F20Tools() { f20_stop(effectPid_); }

    virtual bool onInit() {
        typedef bmw::Delegate<bool, const bmw::Parcel&> Action;
        Action a;
        a.m_obj = this;
#ifdef F20_WITH_EFFECTS
        a.m_exec = &Action::execImpl<F20Tools, &F20Tools::snow>;    addHandler(kActionEffect[kSnow], a);
        a.m_exec = &Action::execImpl<F20Tools, &F20Tools::rain>;    addHandler(kActionEffect[kRain], a);
        a.m_exec = &Action::execImpl<F20Tools, &F20Tools::meteor>;  addHandler(kActionEffect[kMeteor], a);
        a.m_exec = &Action::execImpl<F20Tools, &F20Tools::picture>; addHandler(kActionPicture, a);
        text(kModelPicture, "Install from USB / restore");
        text(kModelNote, "One effect at a time: choosing one switches the other off.");
#endif
        a.m_exec = &Action::execImpl<F20Tools, &F20Tools::restart>; addHandler(kActionRestart, a);
        a.m_exec = &Action::execImpl<F20Tools, &F20Tools::visibility>; addHandler(kState, kVisibilityEvent, a);
        showEffects();
        text(kModelRestart, "asks first");
        return true;
    }

    virtual bool onFinalize() {
        disarm();
        wanted_ = kNone;
        stopEffect();
        return true;
    }

    virtual bool invokeDataUpdate(unsigned key, const bmw::Parcel& data) {
        if (key == kDisarm) {
            unsigned generation;
            if (data.readUInt32(generation) && generation == armGeneration_) disarm();
            return true;
        }
        if (key != kTick) return PluginApp::invokeDataUpdate(key, data);
        tickPending_ = false;
        if (effectPid_ > 0 && f20_reap(effectPid_)) {
            const bool expected = stopping_;
            effectPid_ = -1;
            running_ = kNone;
            stopping_ = false;
            if (wanted_ != kNone) {
                if (expected) startEffect(wanted_);        // switching to another effect
                else {                                     // the worker ended by itself
                    wanted_ = kNone;
                    text(kModelNote, "The effect stopped. See /dev/shmem/f20-tools.log");
                }
                showEffects();
            }
        }
        if (restartPid_ > 0 && f20_reap(restartPid_)) {
            restartPid_ = -1;
            text(kModelRestart, "iDrive did not restart");
        }
        if (effectPid_ > 0 || restartPid_ > 0) schedule();
        return true;
    }
};

extern "C" {
PluginAppInfo pluginAppInfo = {1, "F20Tools", "f20-app", 1, create_app<F20Tools>, destroy_app};
}
