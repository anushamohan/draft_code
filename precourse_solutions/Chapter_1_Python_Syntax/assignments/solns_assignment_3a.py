import random
import string
class RandomStory(object):
    def __init__(self, f, n_gram):
        self.f = f
        self.n_gram = n_gram


    def train(self):
        with open(self.f, "r") as fhand:
            tokens = fhand.read().lower().strip().split()
            tokens = [token.translate(None, string.punctuation).lower() for token in tokens]
            d = {}
              #d3 = {}
            for i in range(len(tokens)-self.n_gram):
                if tuple(tokens[i:i+self.n_gram]) not in d.keys():
                    d[tuple(tokens[i:i+self.n_gram])] = [tokens[i+self.n_gram]]
                else:
                    d[tuple(tokens[i:i+self.n_gram])].append(tokens[i+self.n_gram])

        dict_word = d
        return dict_word

    def generate(self, num_words):
        random.seed(0)
        x = []
        y = random.choice(list(self.train().keys()))
        x.extend(self.train()[y])
        while len(x) < num_words:
            y = random.choice(list(self.train().keys()))
            x.extend(self.train()[y])

        return " ".join(x)

if __name__ == '__main__':
    main()
