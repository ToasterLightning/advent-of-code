import fs from "node:fs";
const input: string = fs.readFileSync("input.txt", "utf8").trimEnd();


const counter: Map<number, number>= new Map();

for (const num of input.split("\n").map(Number)) {
    counter.set(num, (counter.get(num) ?? 0) + 1);
}

const sortedCounter: [number, number][] = Array.from(counter);
sortedCounter.sort((a, b) => b[1] - a[1]);

console.log("Part 1:");

console.log(sortedCounter.slice(0,3));
console.log(sortedCounter.slice(0,3).reduce((acc, cur) => acc * cur[0], 1));

console.log("Part 2:");

console.log(sortedCounter.slice(-3));
console.log(sortedCounter.slice(-3).reduce((acc, cur) => acc * cur[0], 1));

