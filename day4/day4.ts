import fs from "node:fs";
const input: string = fs.readFileSync("input.txt", "utf8").trimEnd();

let count = 0;
for (const code of input.split("\n")) {
    let length = 1;
    for (; length < code.length; length++) {
        let newCode = new Array(length).fill("?");
        let consistent = true;
        for (let i = 0; i < code.length; i++) {
            if (code[i] != "?") {
                if (code[i] != newCode[i%length] && newCode[i%length] != "?") {
                    consistent = false;
                    break;
                }
                newCode[i % length] = code[i];
            }
        }
        if (consistent) {
            break;
        }
    }
    count += length;
}
console.log(count)