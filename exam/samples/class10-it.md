# Class 10 IT, Python basics: a sample question bank for Khoj OS exam mode.
# Import it in the console (Question bank, Import, format Markdown). Each question starts with "## id".

## it10-py-loop
type: mcq
class: 10
subject: IT
chapter: Python
marks: 1
en: Which keyword starts a loop that repeats a fixed number of times?
hi: कौन-सा कीवर्ड ऐसा लूप शुरू करता है जो तय बार दोहराता है?
- [ ] if | if
- [x] for | for
- [ ] def | def
- [ ] print | print

## it10-py-output
type: mcq
class: 10
subject: IT
chapter: Python
marks: 1
en: What does print(len("Kerala")) show?
hi: print(len("Kerala")) क्या दिखाता है?
- [ ] 5 | 5
- [x] 6 | 6
- [ ] 7 | 7
- [ ] Kerala | Kerala

## it10-py-range
type: numeric
class: 10
subject: IT
chapter: Python
marks: 2
en: How many numbers does range(3, 15, 3) give?
hi: range(3, 15, 3) कितनी संख्याएँ देता है?
answer: 4

## it10-calc-sum
type: mcq
class: 10
subject: IT
chapter: Spreadsheets
marks: 1
en: Which formula adds the cells A1 to A10?
hi: कौन-सा सूत्र A1 से A10 तक की सेलों को जोड़ता है?
- [x] =SUM(A1:A10) | =SUM(A1:A10)
- [ ] =ADD(A1-A10) | =ADD(A1-A10)
- [ ] =TOTAL(A1,A10) | =TOTAL(A1,A10)

## it10-web-tag
type: short
class: 10
subject: IT
chapter: Web pages
marks: 2
en: Name the HTML tag for a link, and the attribute that holds its address.
hi: लिंक के लिए HTML टैग और उसका पता रखने वाले एट्रिब्यूट का नाम लिखिए।
rubric: Names the a tag / a टैग बताया | 1
rubric: Names href / href बताया | 1

## it10-py-table
type: practical
class: 10
subject: IT
chapter: Python
marks: 5
en: Write a Python program that reads a number n and prints its multiplication table from n × 1 to n × 10.
hi: एक पायथन प्रोग्राम लिखिए जो संख्या n पढ़े और n × 1 से n × 10 तक उसका पहाड़ा छापे।
rubric: Reads n with input() / input() से n पढ़ा | 1
rubric: Uses a loop / लूप का उपयोग | 2
rubric: Correct output / सही आउटपुट | 2
starter:
```
n = int(input("Number: "))
```
