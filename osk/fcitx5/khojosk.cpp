/*
 * khojosk: a small Fcitx5 module that lets the Khoj on-screen keyboard (khoj-osk) type into the focused field.
 *
 * Fcitx5 is the session's input method (lang/): it holds the Wayland input-method-v2 seat slot, so it alone sees
 * which field has focus and can commit text into it (to GTK apps and the browser over text-input-v3). This module
 * gives the keyboard that path over the session D-Bus, on Fcitx5's own connection:
 *
 *   name in.khoj.Osk, object /in/khoj/Osk, interface in.khoj.Osk1
 *   Commit(s text) -> b            commit text into the focused field (false: no field has focus)
 *   Key(s key) -> b                a key (BackSpace, Return, arrows): true when the engine took it (a phonetic word in
 *                                  progress); false when the keyboard should send it itself (let past the switches)
 *   SetInputMethod(s name) -> b    switch the input method (keyboard-us, hi, keyboard-in, ...) if the group has it
 *   CurrentInputMethod() -> s
 *   Focus() -> u                   the focus flags below, 0 when no field has focus
 *   GrabSwitchKeys(as keys)        while switch scanning is on, these keys ("space", "Return") are the switches:
 *                                  they are taken from the field and reported as SwitchPressed
 *   signal FocusChanged(u flags)   bit 0 focused, 1 password, 2 email, 3 url, 4 number, 5 surrounding text,
 *                                  6 the field asks for no on-screen keyboard
 *   signal InputMethodChanged(s name)
 *   signal SwitchPressed(s key)
 *
 * Nothing typed is logged or kept.
 */
#include <fcitx-module/dbus/dbus_public.h>
#include <fcitx-utils/capabilityflags.h>
#include <fcitx-utils/event.h>
#include <fcitx-utils/dbus/bus.h>
#include <fcitx-utils/dbus/objectvtable.h>
#include <fcitx-utils/key.h>
#include <fcitx-utils/log.h>
#include <fcitx/addonfactory.h>
#include <fcitx/addoninstance.h>
#include <fcitx/addonmanager.h>
#include <fcitx/event.h>
#include <fcitx/inputcontext.h>
#include <fcitx/inputmethodgroup.h>
#include <fcitx/inputmethodmanager.h>
#include <fcitx/inputpanel.h>
#include <fcitx/instance.h>
#include <fcitx/surroundingtext.h>

#include <memory>
#include <string>
#include <vector>

namespace {

using namespace fcitx;

constexpr char kName[] = "in.khoj.Osk";
constexpr char kPath[] = "/in/khoj/Osk";
constexpr char kIface[] = "in.khoj.Osk1";

enum : uint32_t {
    kFocused = 1u << 0,
    kPassword = 1u << 1,
    kEmail = 1u << 2,
    kUrl = 1u << 3,
    kNumber = 1u << 4,
    kSurrounding = 1u << 5,
    kNoOsk = 1u << 6,
};

uint32_t flagsOf(InputContext *ic) {
    if (!ic || !ic->hasFocus()) {
        return 0;
    }
    const auto caps = ic->capabilityFlags();
    uint32_t f = kFocused;
    if (caps.test(CapabilityFlag::Password)) f |= kPassword;
    if (caps.test(CapabilityFlag::Email)) f |= kEmail;
    if (caps.test(CapabilityFlag::Url)) f |= kUrl;
    if (caps.test(CapabilityFlag::Digit) || caps.test(CapabilityFlag::Number) ||
        caps.test(CapabilityFlag::Dialable)) {
        f |= kNumber;
    }
    if (caps.test(CapabilityFlag::SurroundingText)) f |= kSurrounding;
    if (caps.test(CapabilityFlag::NoOnScreenKeyboard)) f |= kNoOsk;
    return f;
}

class KhojOsk;

class KhojOskService : public dbus::ObjectVTable<KhojOskService> {
public:
    explicit KhojOskService(KhojOsk *parent) : parent_(parent) {}

    bool commit(const std::string &text);
    bool key(const std::string &name);
    bool setInputMethod(const std::string &name);
    std::string currentInputMethod();
    uint32_t focus();
    void grabSwitchKeys(const std::vector<std::string> &keys);

    FCITX_OBJECT_VTABLE_SIGNAL(focusChanged, "FocusChanged", "u");
    FCITX_OBJECT_VTABLE_SIGNAL(inputMethodChanged, "InputMethodChanged", "s");
    FCITX_OBJECT_VTABLE_SIGNAL(switchPressed, "SwitchPressed", "s");

private:
    KhojOsk *parent_;
    FCITX_OBJECT_VTABLE_METHOD(commit, "Commit", "s", "b");
    FCITX_OBJECT_VTABLE_METHOD(key, "Key", "s", "b");
    FCITX_OBJECT_VTABLE_METHOD(setInputMethod, "SetInputMethod", "s", "b");
    FCITX_OBJECT_VTABLE_METHOD(currentInputMethod, "CurrentInputMethod", "", "s");
    FCITX_OBJECT_VTABLE_METHOD(focus, "Focus", "", "u");
    FCITX_OBJECT_VTABLE_METHOD(grabSwitchKeys, "GrabSwitchKeys", "as", "");
};

class KhojOsk : public AddonInstance {
public:
    explicit KhojOsk(Instance *instance) : instance_(instance), service_(this) {
        auto *dbusAddon = instance_->addonManager().addon("dbus", true);
        if (!dbusAddon) {
            FCITX_ERROR() << "khojosk: Fcitx5's dbus module is not loaded; the on-screen keyboard cannot type";
            return;
        }
        bus_ = dbusAddon->call<IDBusModule::bus>();
        if (!bus_) {
            return;
        }
        bus_->addObjectVTable(kPath, kIface, service_);
        bus_->requestName(kName, Flags<dbus::RequestNameFlag>{dbus::RequestNameFlag::ReplaceExisting,
                                                               dbus::RequestNameFlag::Queue});
        bus_->flush();

        auto onFocus = [this](Event &event) {
            auto &e = static_cast<InputContextEvent &>(event);
            sendFocus(e.inputContext());
        };
        handlers_.emplace_back(
            instance_->watchEvent(EventType::InputContextFocusIn, EventWatcherPhase::Default, onFocus));
        handlers_.emplace_back(instance_->watchEvent(
            EventType::InputContextFocusOut, EventWatcherPhase::Default, [this](Event &event) {
                // Another field may already have focus (focus moves out of one field, then into the next).
                auto &e = static_cast<InputContextEvent &>(event);
                auto *ic = instance_->mostRecentInputContext();
                sendFlags(ic && ic != e.inputContext() && ic->hasFocus() ? flagsOf(ic) : 0);
            }));
        handlers_.emplace_back(
            instance_->watchEvent(EventType::InputContextCapabilityChanged, EventWatcherPhase::Default, onFocus));
        handlers_.emplace_back(instance_->watchEvent(
            EventType::InputContextSwitchInputMethod, EventWatcherPhase::Default, [this](Event &) { sendIM(); }));
        handlers_.emplace_back(instance_->watchEvent(
            EventType::InputContextKeyEvent, EventWatcherPhase::PreInputMethod, [this](Event &event) {
                if (switchKeys_.empty()) {
                    return;
                }
                auto &e = static_cast<KeyEvent &>(event);
                // The key the on-screen keyboard is sending itself (its Enter key while Return is a switch).
                if (passSym_ != FcitxKey_None && now(CLOCK_MONOTONIC) > passUntil_) {
                    passSym_ = FcitxKey_None;   // that key never came (no field took it): forget it
                }
                if (passSym_ != FcitxKey_None && e.key().sym() == passSym_) {
                    if (e.isRelease()) {
                        passSym_ = FcitxKey_None;
                    }
                    return;
                }
                for (const auto &k : switchKeys_) {
                    if (e.key().check(k)) {
                        if (!e.isRelease()) {
                            service_.switchPressed(k.toString());
                        }
                        e.filterAndAccept();
                        return;
                    }
                }
            }));
        FCITX_INFO() << "khojosk: ready on " << kName;
    }

    Instance *instance() { return instance_; }

    InputContext *focused() {
        auto *ic = instance_->mostRecentInputContext();
        return ic && ic->hasFocus() ? ic : nullptr;
    }

    void passNext(KeySym sym) {
        passSym_ = sym;
        passUntil_ = now(CLOCK_MONOTONIC) + 500000;   // half a second
    }

    void setSwitchKeys(const std::vector<std::string> &names) {
        switchKeys_.clear();
        for (const auto &n : names) {
            Key k(n);
            if (k.isValid()) {
                switchKeys_.push_back(k);
            }
        }
    }

private:
    void sendFocus(InputContext *ic) { sendFlags(flagsOf(ic)); }

    void sendFlags(uint32_t f) {
        if (f == lastFlags_) {
            return;
        }
        lastFlags_ = f;
        service_.focusChanged(f);
        sendIM();
    }

    void sendIM() {
        auto name = instance_->currentInputMethod();
        if (name != lastIM_) {
            lastIM_ = name;
            service_.inputMethodChanged(name);
        }
    }

    Instance *instance_;
    dbus::Bus *bus_ = nullptr;
    KhojOskService service_;
    std::vector<std::unique_ptr<HandlerTableEntry<EventHandler>>> handlers_;
    std::vector<Key> switchKeys_;
    KeySym passSym_ = FcitxKey_None;
    uint64_t passUntil_ = 0;
    std::string lastIM_;
    uint32_t lastFlags_ = 0xffffffffu;
};

bool KhojOskService::commit(const std::string &text) {
    auto *ic = parent_->focused();
    if (!ic || text.empty()) {
        return false;
    }
    ic->commitString(text);
    return true;
}

bool KhojOskService::key(const std::string &name) {
    auto *ic = parent_->focused();
    Key k(name);
    if (!ic || !k.isValid()) {
        return false;
    }
    const bool preedit = !ic->inputPanel().clientPreedit().toString().empty() ||
                         !ic->inputPanel().preedit().toString().empty();
    if (preedit) {
        // A phonetic word in progress: the engine edits it.
        KeyEvent press(ic, k, false);
        ic->keyEvent(press);
        KeyEvent release(ic, k, true);
        ic->keyEvent(release);
        return true;
    }
    // Otherwise the on-screen keyboard sends the key on its own virtual keyboard, with the real keycode, as a
    // physical key; a name alone has no keycode for Fcitx5's forwardKey. That key comes back through here, so it is
    // let past the scanning switches once.
    parent_->passNext(k.sym());
    return false;
}

bool KhojOskService::setInputMethod(const std::string &name) {
    auto &imm = parent_->instance()->inputMethodManager();
    for (const auto &item : imm.currentGroup().inputMethodList()) {
        if (item.name() == name) {
            parent_->instance()->setCurrentInputMethod(name);
            return true;
        }
    }
    return false;
}

std::string KhojOskService::currentInputMethod() { return parent_->instance()->currentInputMethod(); }

uint32_t KhojOskService::focus() { return flagsOf(parent_->focused()); }

void KhojOskService::grabSwitchKeys(const std::vector<std::string> &keys) { parent_->setSwitchKeys(keys); }

class KhojOskFactory : public AddonFactory {
public:
    AddonInstance *create(AddonManager *manager) override { return new KhojOsk(manager->instance()); }
};

} // namespace

FCITX_ADDON_FACTORY(KhojOskFactory);
