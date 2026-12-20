

def combine_adjacent_words(tokens, slots):
    combined_dic = {}
    i = 0
    while i < len(tokens):
        if i < len(tokens) - 1 and slots[i] == slots[i + 1]:
            combined_word = f"{tokens[i]} {tokens[i + 1]}"
            combined_dic[combined_word] = slots[i]
            i += 2
        else:
            combined_dic[tokens[i]] = slots[i]
            i += 1
    return combined_dic

