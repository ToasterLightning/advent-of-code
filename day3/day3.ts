import fs from "node:fs";
const input: string = fs.readFileSync("input.txt", "utf8").trimEnd();

const trees = new Map<string, [number, number]>();
for (const [i, row] of input.split("\n").entries()) {
    for (let j = 0; j < row.length; j++) {
        if (row[j] == "#")
        {
            const tree: [number, number] = [i,j];
            trees.set(JSON.stringify(tree), tree);
        }
    }
}
let count = 0;
for (const tree1 of trees.values()) {
    for (const tree2 of trees.values()) {
        if (tree2[0] - tree1[0] == tree2[1] - tree1[1] && tree2[0] - tree1[0] > 0) {
            const tree3 = JSON.stringify([tree1[0], tree2[1]]);
            const tree4 = JSON.stringify([tree2[0], tree1[1]]);
            if (trees.has(tree3) && trees.has(tree4)) {
                count++;
            }
        }
    }
}
console.log(count)