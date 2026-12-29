"""Checks the code blocks, the messages and the links of docs/writing-specs.md.

Usage: check.py <repository> <work directory of check-guide.sh>
"""
import glob
import re
import sys

repo, work = sys.argv[1:]


def normalise(text):
    """The only differences between the guide and real output that do not count."""
    # The guide cuts the path of a source file to its name.
    text = re.sub(r"(?:\.\./|/)?(?:[\w.-]+/)+(?=[\w.-]+\.(?:qnt|go):\d)", "", text)
    # The duration of a test changes from run to run.
    text = re.sub(r"\(\d+\.\d\ds\)", "(0.00s)", text)
    # The guide shows parts of a file without their indentation.
    return "\n".join(line.strip() for line in text.strip().splitlines())


def read(*patterns):
    files = [f for p in patterns for f in glob.glob(p, recursive=True)]
    return [normalise(open(f, encoding="utf-8").read()) for f in files]


sources = {
    "quint": read(f"{work}/guide/probes/**/*.qnt", f"{repo}/examples/**/*.qnt"),
    "go": read(f"{work}/guide/probes/**/*.go", f"{repo}/examples/**/*.go"),
    "text": read(f"{work}/**/gen.out", f"{work}/**/test.out"),
}
guide = open(f"{repo}/docs/writing-specs.md", encoding="utf-8").read()
checked = 0
bad = 0


def check(ok, kind, what):
    global checked, bad
    checked += 1
    if not ok:
        bad += 1
        print(f"MISSING {kind}: {what}\n")


def occurs(lang, *parts):
    """Whether one file has all the parts."""
    return any(all(normalise(p) in text for p in parts) for text in sources[lang])


for lang, body in re.findall(r"^```(\w*)\n(.*?)^```", guide, re.S | re.M):
    if lang == "go":
        for line in body.strip().splitlines():
            check(occurs("go", line), "go", line)
    elif lang == "quint":
        # A blank line in a spec of the guide can stand for a part left out.
        check(occurs("quint", *body.split("\n\n")), "quint", body)
    else:
        check(lang == "text" and occurs("text", body), lang or "block without a language", body)

# Every quote in the message column of a table.
for table in re.findall(r"(?:^\|.*\|\n)+", guide, re.M):
    rows = [[cell.strip() for cell in row.strip("|").split("|")] for row in table.splitlines()]
    for column, title in enumerate(rows[0]):
        if title.startswith("Message"):
            for row in rows[2:]:
                for quote in re.findall(r"`([^`]+)`", row[column]):
                    check(occurs("text", quote), "message in a table", quote)

        if title == "Variable in traces":
            for row in rows[2:]:
                variable, field = (cell.strip("`") for cell in row[column : column + 2])
                declaration = rf'^{field} +int +`itf:"{variable}"`$'
                found = any(re.search(declaration, text, re.M) for text in sources["go"])
                check(found, "field of State", f"{field} for {variable}")

prose = re.sub(r"^```.*?^```", "", guide, flags=re.S | re.M)
headings = {
    re.sub(r"[^\w\- ]", "", h.lower()).strip().replace(" ", "-") for h in re.findall(r"^#+ (.*)$", prose, re.M)
}
for anchor in re.findall(r"\]\(#([^)]*)\)", prose):
    check(anchor in headings, "heading for the link", "#" + anchor)

for output in glob.glob(f"{work}/guide/probes/*/*-fixed/gen.out"):
    check(open(output).read().endswith("exit 0\n"), "spec that the generator accepts", output)

for line in guide.splitlines():
    if re.search("[\u2013\u2014]", line):
        check(False, "plain hyphen, found a long dash", line)

print(f"{checked} checked, {bad} bad")
sys.exit(bad > 0)
