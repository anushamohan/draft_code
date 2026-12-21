### Fill in each function below. Each function should be a one-liner.
import numpy as np

# Part One:  Matrix vs Vectors
#==============================

def one():
    x = np.array(np.arange(0,100))
    return x.reshape(1,100)



def two():
    x = np.array(np.arange(0, 50.1, 0.50505051))
    return x.reshape((100,1))
    



def three():
    
    return np.array(np.arange(0,36)).reshape(6,6)



def four():
    
    return np.random.randint(9, size=(2, 3))


def five():
    
    return np.eye(6)


def six():
    
    return np.array(np.arange(0,100)).reshape(10,10)

def seven():
    
    return six[:, 0:3]



def eight():
    
    return six[8:, :]




# PART 2: SCALAR OPERATIONS
# =========================

def nine():
    
    return np.array(np.arange(0,10)).reshape(1,10)


V = nine()

def ten(V):
    
    return V + 0.5


def eleven(V):
    
    return V * -2


def twelve(V):
    
    return V + np.full((1,10), 0.5)


# PART 3: MATRIX / VECTOR Multiplication
# ======================================
def thirteen():
    row_vector = (np.array([1,2,3])).reshape(1,3)
    column_vector = row_vector.reshape(3,1)
    square_matrix = np.array(np.arange(0,9)).reshape(3,3)
    return row_vector, column_vector, square_matrix

column_vector = thirteen()[1]
row_vector = thirteen()[0]
square_matrix = thirteen()[2]

def fourteen(column_vector, row_vector):
    mul = []
    for i in range(len(cv)):
        for j in range(len(cv)):
            mul.append(cv[i]*rv[j])
    return (np.array(mul)).reshape(3,3)



def fifteen(column_vector, row_vector, square_matrix):
    
    c_answer = np.dot(square_matrix, column_vector)
    r_answer = np.dot(row_vector, square_matrix)

    return c_answer, r_answer



def sixteen(column_vector, row_vector):
    
    return np.dot(row_vector, column_vector)


# PART 4: MATRIX MATRIX MULTIPLICATION
# ====================================
def seventeen():
    
    answer_one = False
    answer_two = None
    answer_three = True
    answer_four = '4 x 2'
    
    return answer_one, answer_two, answer_three, answer_four


def eighteen():
    
    rand_matrix = (np.array(np.arange(0,18))).reshape(3,6)
    rand_matrix.dot(rand_matrix.T)
    
    return rand_matrix.dot(rand_matrix.T)



# PART 5: Elementwise Matrix Operations
#======================================
def nineteen():
    
    A = (np.array(np.arange(0,12))).reshape(6,2)
    B = (np.array(np.arange(12,24))).reshape(6,2)
    answer_square = A*A
    answer_add = A + B
    answer_subtract = A - B
    answer_multiply = A * B
    answer_divide = A / B
    
    return answer_square, answer_add, answer_subtract, answer_multiply, answer_divide
    

def twenty():
    
    A = (np.array(np.arange(1,5))).reshape(4,1)
    B = (np.array(np.arange(100,400, 100.0))).reshape(1,3)
    
    return np.add(A,B)



def twenty_one():
    return (np.array(np.linspace(0, 99, num = 100))).reshape(10,10)

M = twenty_one()

def twenty_two(M):
    M_sum = M.sum()
    M_mean = M.mean()
    M_std = M.std()
    
    
    return M_sum, M_mean, M_std 



def twenty_three(M):
    col_sum = M.sum(axis = 0)
    col_mean = M.mean(axis = 0)
    col_std = M.std(axis = 0)
    
    return col_sum, col_mean, col_std  
    



def twenty_four(M):
    
    row_sum = M.sum(axis = 1)
    row_mean = M.mean(axis = 1)
    row_std = M.std(axis = 1)
    
    return row_sum, row_mean, row_std 
