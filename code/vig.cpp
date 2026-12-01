// Author: Amer Karim
#include <cstdio>
#include <string>
#include <cctype>
using namespace std;
string vig(string t,string k,int d){string o;int j=0;for(char ch:t){if(isalpha((unsigned char)ch)){int b=isupper((unsigned char)ch)?65:97;int s=(toupper(k[j%k.size()])-65)*d;o+=(char)(((ch-b+s)%26+26)%26+b);j++;}else o+=ch;}return o;}
int main(){string m="Every day with you feels like the best day of my life.";string e=vig(m,"HEART",1);printf("%s\n%s\n",e.c_str(),vig(e,"HEART",-1)==m?"true":"false");}
