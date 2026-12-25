import fs from "node:fs";
const input: string = fs.readFileSync("input.txt", "utf8").trimEnd();

function lengthOfNewCode(oldCode: string): number {
    let length = 1;
    for (; length < oldCode.length; length++) {
        let newCode = new Array(length).fill("?");
        let consistent = true;
        for (let i = 0; i < oldCode.length; i++) {
            if (oldCode[i] != "?") {
                if (oldCode[i] != newCode[i%length] && newCode[i%length] != "?") {
                    consistent = false;
                    break;
                }
                newCode[i % length] = oldCode[i];
            }
        }
        if (consistent) {
            break;
        }
    }
    return length
}

console.log("Part 1:")
let count = 0;
for (const oldCode of input.split("\n")) {
    count += lengthOfNewCode(oldCode)
}
console.log(count)

console.log("Part 2:")
console.log(lengthOfNewCode(input.replaceAll("\n", "")))