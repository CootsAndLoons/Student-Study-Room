const startButton = document.getElementById("start");
const stopButton = document.getElementById("stop");
const resetButton = document.getElementById("reset");

const hrSpan = document.getElementById("hr");
const minSpan = document.getElementById("min");
const secSpan = document.getElementById("sec");
const countSpan = document.getElementById("count");

let hour = 0;
let minute = 0;
let second = 0;
let count = 0;
let timer = null;

startButton.addEventListener('click', function () {
    if (!timer) {
        timer = setInterval(stopWatch, 10);
    }
});

stopButton.addEventListener('click', function () {
    if (timer) {
        clearInterval(timer);
        timer = null;
    }
});

resetButton.addEventListener('click', function () {
    if (timer) {
        clearInterval(timer);
        timer = null;
    }
    hour = 0;
    minute = 0;
    second = 0;
    count = 0;
    hrSpan.textContent = '00';
    minSpan.textContent = '00';
    secSpan.textContent = '00';
    countSpan.textContent = '00';
});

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

    hrSpan.textContent = pad(hour);
    minSpan.textContent = pad(minute);
    secSpan.textContent = pad(second);
    countSpan.textContent = pad(count);
}

function pad(unit) {
    return unit < 10 ? "0" + unit : unit;
}

export { stopWatch, pad };