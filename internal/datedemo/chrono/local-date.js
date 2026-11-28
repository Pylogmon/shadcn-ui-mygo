// Run Chrono with the reference's IANA location. Goja's built-in Date uses
// the process time zone, so keep Date instances and use UTC accessors on
// temporary dates shifted into the current parser's local wall clock.
(() => {
  const NativeDate = Date;
  const wallDate = (date) => new NativeDate(date.getTime() + chronoOffset(date.getTime()));

  class LocalDate extends NativeDate {
    constructor(...args) {
      if (args.length < 2) {
        super(...args);
      } else {
        super(chronoLocalEpoch(NativeDate.UTC(...args)));
      }
    }

    getDay() {
      return wallDate(this).getUTCDay();
    }

    getTimezoneOffset() {
      return -chronoOffset(this.getTime()) / 60000;
    }
  }

  for (const field of ["FullYear", "Month", "Date", "Hours", "Minutes", "Seconds", "Milliseconds"]) {
    LocalDate.prototype[`get${field}`] = function () {
      return wallDate(this)[`getUTC${field}`]();
    };
    LocalDate.prototype[`set${field}`] = function (...args) {
      const wall = wallDate(this)[`setUTC${field}`](...args);
      return this.setTime(chronoLocalEpoch(wall));
    };
  }

  globalThis.Date = LocalDate;
})();
