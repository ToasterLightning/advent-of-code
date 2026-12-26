import fs from "node:fs";
const input: string = fs.readFileSync("input.txt", "utf8").trimEnd();

type Button = (str: string) => string;

const buttons: Button[] = [(str) => str];

for (const button of input.replaceAll("[","").replaceAll("]","").split(" ")) {
    if (button === "oct") {
        buttons.push((str) => {
            return parseInt(str, 10).toString(8);
        });
    } else if (button === "bksp") {
        buttons.push((str) => {
            if (str.length === 1) {
                return "0";
            }
            return str.slice(0, -1);
        });
    } else if (button[0] === "*") {
        buttons.push((str) => String(parseInt(str)*parseInt(button.slice(1))));
    } else if (button[0] === "/") {
        buttons.push((str) => String(Math.floor(parseInt(str)/parseInt(button.slice(1)))));
    } else if (button.split("->").length == 2) {
        buttons.push((str) => {
            let vals = button.split("->");
            return str.replaceAll(vals[0], vals[1])
        })
    } else {
        buttons.push((str) => {
            if (str === "0") {
                return button
            }
            return str + button
        })
    }
}

console.log("Part 1:")
const answers = new Set<string>("0");
for (let i = 0; i < buttons.length; i++) {
    for (let j = 0; j < buttons.length; j++)
    {
        for (let k = 0; k < buttons.length; k++) {
            answers.add(buttons[k](buttons[j](buttons[i]("0"))))
        }
    }
}
console.log(Array.from(answers).reduce((acc: number, val: string)=> acc + parseInt(val),0));

console.log("Part 2:");
let leftToCheck = Array.from(answers);
while (leftToCheck.length > 0)
{
    const newlyFound = [];
    for (const str of leftToCheck) {
        for (const button of buttons)
        {
            const val = button(str);
            if (!answers.has(val) && val.length <= 4)
            {
                answers.add(val);
                newlyFound.push(val);
            }
        }
    }
    leftToCheck = newlyFound;
}
console.log(Array.from(answers).reduce((acc: number, val: string)=> acc + parseInt(val),0));