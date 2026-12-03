import fs from "node:fs";
const input: string = fs.readFileSync("input.txt", "utf8").trimEnd();

const colorMod: Record<string, number> = {
    r: 0, o: 1, y: 2, g: 3, b: 4, v: 5
};
const counter: Record<string, number> = {
    r: 0, o: 0, y: 0, g: 0, b: 0, v: 0
}

let cur = 0;
for (const waypoint of input) {
    let offset = colorMod[waypoint] - (cur % 6);
    if (offset <= 0) {
        offset += 6;
    }
    cur += offset;
    counter[waypoint] += 1
}

console.log("Part 1:");
console.log(cur);

console.log("Part 2:")
cur = 0;
for (const char of "rvbgyo") {
    if (counter[char] > 0) {
        let offset = colorMod[char] - (cur % 6);
        if (offset <= 0) {
            offset += 6;
        }
        cur += offset;
        cur += (counter[char] - 1) * 6
    }
}
console.log(counter)
console.log(cur)



