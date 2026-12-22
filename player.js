// Playback controls. The animation itself is SMIL and does not need this.
(() => {
  const root = document.currentScript?.closest("svg");
  if (!root?.pauseAnimations) return;
  const settle = root.dataset.settle.split(" ").map(Number);
  const transition = Number(root.dataset.transition);
  const duration = Number(root.dataset.duration);
  const last = settle.length - 1;
  const $ = (s) => root.querySelector(s);
  const captions = [...root.querySelectorAll(".caption")].map((c) => c.firstChild?.data ?? "");
  const scrub = $(".scrub");
  let playing = true;
  let target = null; // { time, step } while playing a single step

  const now = () => root.getCurrentTime() % duration;
  const start = (k) => settle[k] - transition;
  const step = () => {
    const t = now();
    let k = last;
    while (k > 0 && t < start(k)) k--;
    return k;
  };

  function refresh() {
    $(".icon-play").setAttribute("display", playing ? "none" : "inline");
    $(".icon-pause").setAttribute("display", playing ? "inline" : "none");
    $("[data-action=play]").setAttribute("aria-label", playing ? "Pause" : "Play");
    const k = step();
    scrub.setAttribute("aria-valuenow", k);
    scrub.setAttribute("aria-valuetext", captions[k] || `Step ${k}`);
  }
  function pause() {
    playing = false;
    target = null;
    root.pauseAnimations();
  }
  function play() {
    playing = true;
    target = null;
    root.unpauseAnimations();
  }
  function show(k) {
    pause();
    root.setCurrentTime(settle[k]);
  }
  function next() {
    const k = step();
    if (k === last) return show(0);
    playing = false;
    if (now() < start(k + 1)) root.setCurrentTime(start(k + 1));
    // An absolute time, so a throttled tab cannot loop past it unnoticed.
    target = { time: root.getCurrentTime() - now() + settle[k + 1], step: k + 1 };
    root.unpauseAnimations();
  }
  const back = () => show(Math.max(0, step() - 1));
  const actions = { back, next, play: () => (playing ? pause() : play()) };

  for (const b of root.querySelectorAll(".button")) {
    const act = () => { actions[b.dataset.action](); refresh(); };
    b.addEventListener("click", act);
    b.addEventListener("keydown", (e) => {
      if (e.key !== "Enter" && e.key !== " ") return;
      e.preventDefault();
      act();
    });
  }

  let resume = null; // while dragging: whether to play again afterwards
  function drag(e) {
    const box = scrub.getBoundingClientRect();
    const f = Math.min(Math.max((e.clientX - box.left) / box.width, 0), 0.9999);
    root.setCurrentTime(f * duration);
    refresh();
  }
  scrub.addEventListener("pointerdown", (e) => {
    resume = playing;
    pause();
    scrub.setPointerCapture(e.pointerId);
    drag(e);
  });
  scrub.addEventListener("pointermove", (e) => { if (resume !== null) drag(e); });
  scrub.addEventListener("lostpointercapture", () => {
    if (resume) play();
    resume = null;
    refresh();
  });
  scrub.addEventListener("keydown", (e) => {
    const k = { ArrowLeft: step() - 1, ArrowRight: step() + 1, Home: 0, End: last }[e.key];
    if (k === undefined) return;
    e.preventDefault();
    show(Math.min(Math.max(k, 0), last));
    refresh();
  });

  (function tick() {
    if (target && root.getCurrentTime() >= target.time) show(target.step);
    if (playing || target) refresh();
    requestAnimationFrame(tick);
  })();

  root.setAttribute("role", "group"); // role=img would hide the buttons
  $(".controls").removeAttribute("display");
  if (matchMedia("(prefers-reduced-motion: reduce)").matches) pause();
  refresh();
})();
