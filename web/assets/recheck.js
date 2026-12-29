// The "Just fixed a name?" bar, shared by the local web page and the GitHub
// Pages site. While there are names to fix it loads the competition again
// once a minute, or when "Check now" is pressed.
//
//   var r = createRecheck(result, check)
//     result   the element that holds the bar (.recheck)
//     check()  loads the competition, draws it in result if anything
//              changed, and returns a promise of whether it did
//   r.start(at)  the competition was loaded at this time (default: now)
//   r.stop()     another competition is being loaded
//
// It waits while the page is hidden. A check that is due by then runs as soon
// as the page is shown, so it is there when someone comes back from fixing a
// name on the WCA website. A check that fails is tried again a minute later.
window.createRecheck = function (result, check) {
  "use strict";
  var EVERY = 60000;
  var last = 0;        // when the competition was last checked
  var timer = 0;       // ticks once a second while there is a bar
  var running = null;  // the check that is running

  function clock() {
    var d = new Date(last);
    return ("0" + d.getHours()).slice(-2) + ":" + ("0" + d.getMinutes()).slice(-2);
  }
  function part(name) { return result.querySelector("[data-recheck-" + name + "]"); }

  function status(before, strong, after) {
    var b = document.createElement("b");
    b.textContent = strong;
    part("status").replaceChildren(before, b, after || "");
  }
  function busy(on) {
    var button = part("now");
    button.disabled = on;
    button.querySelector("span").textContent = on ? "Checking…" : "Check now";
    button.querySelector("svg").classList.toggle("spin", on);
    // Not in the live region: a screen reader must not read every second.
    part("next").hidden = on;
  }
  function tick() {
    if (!timer || running || document.hidden) return;
    var left = last + EVERY - Date.now();
    if (left <= 0) return run();
    part("next").querySelector("b").textContent = Math.ceil(left / 1000) + " s";
  }

  function stop() {
    clearInterval(timer);
    timer = 0;
    running = null; // what it finds no longer matters
  }
  function watch() {
    stop();
    if (!part("status")) return false;
    timer = setInterval(tick, 1000);
    return true;
  }

  function run() {
    var focused = document.activeElement === part("now");
    var me = running = {};
    busy(true);
    part("status").textContent = "Checking WCA…";
    Promise.resolve().then(check).then(function (changed) {
      return changed ? "list updated" : "no change on WCA yet";
    }, function () { return ""; }).then(function (outcome) {
      if (running !== me) return;
      last = Date.now();
      if (!watch()) {
        result.insertAdjacentHTML("afterbegin", '<div class="box ok" role="status"><strong>✓ All names are fixed.</strong> ' +
          "The check-in files below are up to date (" + clock() + ").</div>");
        return;
      }
      busy(false);
      if (outcome) status("Checked at " + clock() + ": ", outcome);
      else status("", "Could not reach WCA", " at " + clock());
      if (focused) part("now").focus({ preventScroll: true });
      tick();
    });
  }

  document.addEventListener("visibilitychange", tick);
  result.addEventListener("click", function (e) {
    if (e.target.closest("[data-recheck-now]") && timer && !running) run();
  });

  return {
    start: function (at) {
      last = at || Date.now();
      if (!watch()) return;
      busy(false);
      status("Last checked ", clock());
      tick();
    },
    stop: stop
  };
};
