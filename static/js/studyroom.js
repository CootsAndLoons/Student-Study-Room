
// Logic adapted from stopwatch.js
const startButton = document.getElementById("start");
const stopButton = document.getElementById("stop");
const resetButton = document.getElementById("reset");

const hrSpan = document.getElementById("hr");
const minSpan = document.getElementById("min");
const secSpan = document.getElementById("sec");
// const countSpan = document.getElementById("count"); // Optional if we want ms

let hour = 0;
let minute = 0;
let second = 0;
let count = 0;
let timer = null;

if (startButton) {
  startButton.addEventListener('click', function () {
      if (!timer) {
          timer = setInterval(stopWatch, 10);
      }
  });
}

if (stopButton) {
  stopButton.addEventListener('click', function () {
      if (timer) {
          clearInterval(timer);
          timer = null;
      }
  });
}

if (resetButton) {
  resetButton.addEventListener('click', function () {
      if (timer) {
          clearInterval(timer);
          timer = null;
      }
      hour = 0;
      minute = 0;
      second = 0;
      count = 0;
      
      updateDisplay();
  });
}

function updateDisplay() {
  if(hrSpan) hrSpan.textContent = pad(hour);
  if(minSpan) minSpan.textContent = pad(minute);
  if(secSpan) secSpan.textContent = pad(second);
  // if(countSpan) countSpan.textContent = pad(count);
}

function stopWatch() {
    count++;

    if (count == 100) {
        second++;
        count = 0;
    }

    if (second == 60) {
        minute++;
        second = 0;
    }

    if (minute == 60) {
        hour++;
        minute = 0;
    }

    updateDisplay();
}

function pad(unit) {
    return unit < 10 ? "0" + unit : unit;
}

// Auto-start or other logic can go here
// TODO: Add WebSocket logic here to sync with server if needed
