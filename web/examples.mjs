// The examples of the page (index.html), each with the standard input it
// starts with. scripts/check-wasm.mjs runs every one of them.
export const sep = "᛬";
export const item = "᛫";
export const open = "᚛";
export const close = "᚜";

// insertAt puts text at the cursor of a text area or field, in place of what is selected; with after,
// the cursor ends up between text and after (for a string literal's marks). It fires input, as typing
// would, and leaves the focus where it is. inputAt also gives the field the focus.
export function insertAt(area, text, after = "") {
  const { selectionStart: a, selectionEnd: b, value } = area;
  area.value = value.slice(0, a) + text + after + value.slice(b);
  area.selectionStart = area.selectionEnd = a + text.length;
  area.dispatchEvent(new Event("input"));
}
export function inputAt(area, text, after = "") {
  insertAt(area, text, after);
  area.focus();
}
export const examples = {
  hello: `print(${open}Hello, world${close})${sep}\nFUNC greet(name String) String {\n    RETURN ${open}ᚺᚨᛚ ${close} + name + ${open}!${close}\n}\nprint(greet(${open}ᚱᛁᛊᛏᚨ${close}))${sep}\nprint(len(${open}ᚱᛁᛊᛏᚨ${close}))`,
  basic: `x := 7 - 3${sep}\nVAR big Bool = x > 3${sep}\nprint(x)${sep}\nprint(big)`,
  control: `VAR i Int${sep}\nFOR i < 5 {\n    i = i + 1${sep}\n    IF i == 3 {\n        CONTINUE\n    }\n    print(i * i)\n}`,
  fizzbuzz: `VAR i Int${sep}\nFOR i < 15 {\n    i = i + 1${sep}\n    IF i % 15 == 0 {\n        print(${open}FizzBuzz${close})\n    } ELSE IF i % 3 == 0 {\n        print(${open}Fizz${close})\n    } ELSE IF i % 5 == 0 {\n        print(${open}Buzz${close})\n    } ELSE {\n        print(i)\n    }\n}`,
  input: `n := readInt()${sep}\nVAR sum Int${sep}\nVAR i Int${sep}\nFOR i < n {\n    sum = sum + readInt()${sep}\n    i = i + 1\n}\nprint(sum)${sep}\nprint(${open}Hello, ${close} + readString())${sep}\nprint(readLine())`,
  arrays: `n := readInt()${sep}\nVAR a []Int${sep}\nVAR i Int${sep}\nFOR i < n {\n    push(a${item} readInt())${sep}\n    i = i + 1\n}\nb := a${sep}\nb[0] = 100${sep}\nprint(a)${sep}\ngrid := fill(2${item} fill(3${item} 0))${sep}\ngrid[1][2] = len(a)${sep}\nprint(grid[0])${sep}\nprint(grid[1])`,
  float: `n := readInt()${sep}\nVAR sum Float${sep}\nVAR i Int${sep}\nFOR i < n {\n    sum = sum + readFloat()${sep}\n    i = i + 1\n}\nprint(sum / toFloat(n))${sep}\nprint(sqrt(2.0))${sep}\nprint(toInt(-7.9))${sep}\nprint(0.1 + 0.2)`,
  builtins: `n := readInt()${sep}\nVAR a []Int${sep}\nVAR i Int${sep}\nFOR i < n {\n    push(a${item} readInt())${sep}\n    i = i + 1\n}\nsort(a)${sep}\nprint(a)${sep}\nwrite(min(a[0]${item} 10))${sep}\nwrite(${open} ${close})${sep}\nprint(max(abs(-3)${item} 2))${sep}\nVAR mask Int${sep}\nFOR mask < 1 << 3 {\n    IF mask & 1 == 1 {\n        write(mask)${sep}\n        write(${open} ${close})\n    }${sep}\n    mask = mask + 1\n}\nprint(${open}${close})`,
  strings: `s := readLine()${sep}\nprint(len(s))${sep}\nprint(s[0] + s[len(s) - 1])${sep}\nc := chars(s)${sep}\nreverse(c)${sep}\nprint(join(c${item} ${open}${close}))${sep}\nVAR i Int${sep}\nVAR digits Int${sep}\nFOR i < len(s) {\n    IF s[i] >= ${open}0${close} && s[i] <= ${open}9${close} {\n        digits = digits + ord(s[i]) - ord(${open}0${close})\n    }${sep}\n    i = i + 1\n}\nprint(digits)${sep}\nprint(toString(digits) + ${open} / 3 = ${close} + toFixed(toFloat(digits) / 3.0${item} 2))${sep}\nprint(toInt(slice(s${item} 6${item} 10)) + 1)`,
  functions: `FUNC fact(n Int) Int {\n    IF n <= 1 {\n        RETURN 1\n    }\n    RETURN n * fact(n - 1)\n}\nFUNC gcd(a Int${item} b Int) Int {\n    FOR b != 0 {\n        t := a % b${sep}\n        a = b${sep}\n        b = t\n    }\n    RETURN a\n}\nprint(fact(10))${sep}\nprint(gcd(1071${item} 462))`,
  heap: "n := readInt()᛬\nm := readInt()᛬\nVAR to []Int᛬\nVAR cost []Int᛬\nVAR next []Int᛬\nhead := fill(n᛫ -1)᛬\nVAR i Int᛬\nFOR i < m {\n    a := readInt()᛬\n    b := readInt()᛬\n    c := readInt()᛬\n    push(to᛫ b)᛬\n    push(cost᛫ c)᛬\n    push(next᛫ head[a])᛬\n    head[a] = len(to) - 1᛬\n    i = i + 1\n}\ndist := fill(n᛫ -1)᛬\nVAR q Heap[Int]᛬\npush(q᛫ 0)᛬\nFOR len(q) > 0 {\n    x := pop(q)᛬\n    d := x / n᛬\n    v := x % n᛬\n    IF dist[v] >= 0 {\n        CONTINUE\n    }\n    dist[v] = d᛬\n    e := head[v]᛬\n    FOR e >= 0 {\n        IF dist[to[e]] < 0 {\n            push(q᛫ (d + cost[e]) * n + to[e])\n        }\n        e = next[e]\n    }\n}\nprint(dist)",
  set: "n := readInt()᛬\nVAR seen Set[Int]᛬\nVAR i Int᛬\nFOR i < n {\n    add(seen᛫ readInt())᛬\n    i = i + 1\n}\nprint(len(seen))᛬\nprint(keys(seen))᛬\nq := readInt()᛬\ni = 0᛬\nFOR i < q {\n    x := readInt()᛬\n    write(atMost(seen᛫ x᛫ -1))᛬\n    write(᚛ ᚜)᛬\n    print(atLeast(seen᛫ x᛫ -1))᛬\n    i = i + 1\n}",
  map: "n := readInt()᛬\nVAR count Map[String]Int᛬\nVAR i Int᛬\nFOR i < n {\n    w := readString()᛬\n    count[w] = get(count᛫ w᛫ 0) + 1᛬\n    i = i + 1\n}\nwords := keys(count)᛬\ni = 0᛬\nFOR i < len(words) {\n    print(words[i] + ᚛ ᚜ + toString(count[words[i]]))᛬\n    i = i + 1\n}\nprint(has(count᛫ ᚛ᚱᛁᛊᛏᚨ᚜))",
  classes: "INTERFACE Shape {\n    FUNC area() Int᛬\n    FUNC name() String᛬\n}\nCLASS Rect {\n    w Int᛬\n    h Int᛬\n    FUNC area() Int {\n        RETURN SELF.w * SELF.h᛬\n    }\n    FUNC name() String {\n        RETURN ᚛rect᚜᛬\n    }\n}\nCLASS Square {\n    side Int᛬\n    FUNC area() Int {\n        RETURN SELF.side * SELF.side᛬\n    }\n    FUNC name() String {\n        RETURN ᚛square᚜᛬\n    }\n}\nsq := Square(3)᛬\nVAR shapes []Shape᛬\npush(shapes᛫ Rect(2᛫ 5))᛬\npush(shapes᛫ sq)᛬\nsq.side = 4᛬\nVAR total Int᛬\nVAR i Int᛬\nFOR i < len(shapes) {\n    print(shapes[i].name() + ᚛ ᚜ + toString(shapes[i].area()))᛬\n    total = total + shapes[i].area()᛬\n    i = i + 1᛬\n}\nprint(total)",
};

// inputs is the standard input each example starts with.
export const inputs = {
  input: "3\n10 20 30\nᚱᛁᛊᛏᚨ\nrunes and spaces\n",
  arrays: "4\n3 1 4 1\n",
  float: "3\n1.5 2.25 -0.5\n",
  builtins: "5\n3 1 4 1 5\n",
  strings: "ᚱᛁᛊᛏᚨ 2026\n",
  heap: "5 6\n0 1 4\n0 2 1\n2 1 2\n1 3 1\n2 3 5\n3 4 3\n",
  set: "7\n5 3 9 3 12 5 1\n3\n4\n9\n13\n",
  map: "6\nᚱᛁᛊᛏᚨ rune ᚱᛁᛊᛏᚨ circle rune ᚱᛁᛊᛏᚨ\n",
};
