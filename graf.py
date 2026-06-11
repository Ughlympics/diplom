import pandas as pd
import matplotlib.pyplot as plt

#exp 1
df = pd.read_csv("experiment1.csv")

plt.plot(
    df["gamma"],
    df["avg_influential_voters"],
    marker='o'
)

plt.xlabel("Whale stake concentration (gamma)")
plt.ylabel("Average influential voters")

plt.title("Вплив нерівності")

plt.grid()

plt.show()


#exp 2

df = pd.read_csv("experiment2.csv")

plt.plot(
    df["attacker_share"],
    df["capture_probability"]
)

plt.xlabel("Attacker stake share")
plt.ylabel("Capture probability")

plt.title("Стійкість до картельних змов(випадково)")

plt.grid()

plt.show()

################
df = pd.read_csv("experiment2_unfair.csv")

plt.plot(
    df["attacker_share"],
    df["capture_probability"]
)

plt.xlabel("Attacker stake share")
plt.ylabel("Capture probability")

plt.title("Стійкість до картельних змов(підкручено)")

plt.grid()

plt.show()

#exp 3
df = pd.read_csv("experiment3_fair.csv")

plt.plot(
    df["participation_rate"],
    df["capture_probability"],
    marker='o'
)

plt.xlabel("Voter participation rate")
plt.ylabel("Capture probability")

plt.title("Апатія виборців(випадково)")

plt.grid()

plt.show()


df = pd.read_csv("experiment3.csv")

plt.plot(
    df["participation_rate"],
    df["capture_probability"],
    marker='o'
)

plt.xlabel("Voter participation rate")
plt.ylabel("Capture probability")

plt.title("Апатія виборців(підкручено)")

plt.grid()

plt.show()