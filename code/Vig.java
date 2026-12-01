// Author: Amer Karim. Run: java Vig.java
public class Vig{static String vig(String t,String k,int d){StringBuilder o=new StringBuilder();int j=0;for(char ch:t.toCharArray()){if(Character.isLetter(ch)){int b=Character.isUpperCase(ch)?65:97;int s=(Character.toUpperCase(k.charAt(j%k.length()))-65)*d;o.append((char)((((ch-b+s)%26)+26)%26+b));j++;}else o.append(ch);}return o.toString();}
public static void main(String[] a){String m="Every day with you feels like the best day of my life.";String e=vig(m,"HEART",1);System.out.println(e);System.out.println(vig(e,"HEART",-1).equals(m));}}
