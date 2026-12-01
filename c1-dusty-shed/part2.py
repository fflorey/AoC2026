# read the input-file txt from disk


number_count={}

with open('input.long.txt', 'r') as file:
	content = file.read()
	numbers = [int(line) for line in content.splitlines()]
	# use a key value list to count occurrences of each number
	for number in numbers:
		if number in number_count:
			number_count[number] += 1
		else:
			number_count[number] = 1
	# sort the numbers by their count in descending order
	number_count = dict(sorted(number_count.items(), key=lambda item: item[1], reverse=False))

print(number_count)
# print the top three most frequent numbers
result=1
for i, (number, count) in enumerate(number_count.items()):
	if i >= 3:
		break
	print(f"{number}: {count}")
	result *= number

print ("Result: ", result)
