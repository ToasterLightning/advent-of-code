import fs from "node:fs";
const input: string = fs.readFileSync("input.txt", "utf8").trimEnd();

const colorMod: Record<string, number> = {
    r: 0,
    o: 1,
    y: 2,
    g: 3,
    b: 4,
    v: 5
};

let cur = 0;
for (const waypoint of input)
{
    let offset = colorMod[waypoint] - (cur % 6);
    if (offset <= 0) {
        offset += 6;
    }
    cur += offset;
}
console.log(cur);
