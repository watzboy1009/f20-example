// Virtual clock for host runs: turns the plugin's self-posted timer messages into events at
// "now + delay" and delivers them in time order, so a 5 s confirmation window takes no real time.
// Used by tests/test_restart_cases.cpp and simulator/restart_sim.cpp.
#ifndef F20_SIM_CLOCK_H
#define F20_SIM_CLOCK_H

#include "fake_bmw.h"
#include <vector>

struct SimTimer { unsigned due; unsigned seq; FakePost post; };

template <class App>
class SimClock {
    App* app_;
    std::vector<SimTimer> queue_;
    unsigned seq_;
public:
    unsigned now;   // virtual milliseconds since start

    explicit SimClock(App* app) : app_(app), seq_(0), now(0) {}

    // Picks up timers the plugin posted since the last call.
    void collect() {
        for (size_t i = 0; i < fake_posts.size(); ++i) {
            SimTimer t;
            t.due = now + fake_posts[i].delay;
            t.seq = seq_++;
            t.post = fake_posts[i];
            queue_.push_back(t);
        }
        fake_posts.clear();
    }

    size_t pending() { collect(); return queue_.size(); }

    // Moves time forward by ms, delivering every timer that falls due on the way (in order).
    void advance(unsigned ms) {
        const unsigned target = now + ms;
        for (;;) {
            collect();
            size_t best = queue_.size();
            for (size_t i = 0; i < queue_.size(); ++i)
                if (queue_[i].due <= target && (best == queue_.size() || queue_[i].due < queue_[best].due ||
                    (queue_[i].due == queue_[best].due && queue_[i].seq < queue_[best].seq)))
                    best = i;
            if (best == queue_.size()) break;
            SimTimer t = queue_[best];
            queue_.erase(queue_.begin() + best);
            now = t.due;
            if (t.post.id != 0x40000003u || t.post.words.empty()) continue;
            bmw::Parcel data;
            for (size_t j = 1; j < t.post.words.size(); ++j) data.writeUInt32(t.post.words[j]);
            app_->invokeDataUpdate(t.post.words[0], data);
        }
        now = target;
        collect();
    }
};

#endif
