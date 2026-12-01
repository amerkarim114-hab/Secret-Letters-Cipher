# Vigenere cipher. Author: Amer Karim
def vig(t,k,d=1):
    o=[];j=0
    for ch in t:
        if ch.isalpha():
            b=65 if ch.isupper() else 97
            s=(ord(k[j%len(k)].upper())-65)*d
            o.append(chr((ord(ch)-b+s)%26+b));j+=1
        else:o.append(ch)
    return "".join(o)
m="Every day with you feels like the best day of my life."
e=vig(m,"HEART");print(e);print(str(vig(e,"HEART",-1)==m).lower())
