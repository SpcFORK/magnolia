// Build-time class-file transformer; it does not execute Flash or provide a
// JVM host service. Uses the JDK's ASM only as an offline class-file writer.
// Original Flash.class remains untouched. The exact expected original SHA and
// switch shape are checked before a distinct output class is written.
import java.io.IOException;
import java.nio.file.Files;
import java.nio.file.Path;
import java.nio.file.Paths;
import java.security.MessageDigest;
import java.util.Arrays;
import jdk.internal.org.objectweb.asm.ClassReader;
import jdk.internal.org.objectweb.asm.ClassVisitor;
import jdk.internal.org.objectweb.asm.ClassWriter;
import jdk.internal.org.objectweb.asm.Label;
import jdk.internal.org.objectweb.asm.MethodVisitor;
import jdk.internal.org.objectweb.asm.Opcodes;

public final class Flash5DispatchTransformer implements Opcodes {
    private static final String FLASH = "com/macromedia/flash/Flash";
    private static final String PARSER = "com/macromedia/flash/SParser";
    private static final String STACK = "com/macromedia/flash/Flash5ActionStack";
    private static final String CONTEXT = "com/macromedia/flash/Flash5AutomaticContext";
    private static final String PLAYER = "com/macromedia/flash/ScriptPlayer";
    private static final String FIELD = "__flash5Context";
    private static final String ORIGINAL_SHA = "74bea8580390e8488cce578ac0d09370c1e7cc73109817dd923b1e54551313bc";
    private static String sha(byte[] b) throws Exception {
        StringBuilder out=new StringBuilder();
        for (byte x:MessageDigest.getInstance("SHA-256").digest(b))
            out.append(String.format("%02x",x & 255));
        return out.toString();
    }
    public static void main(String[] args) throws Exception {
        if (args.length != 2) throw new IllegalArgumentException("input Flash.class and new output path required");
        Path input=Paths.get(args[0]), output=Paths.get(args[1]);
        if (Files.exists(output)) throw new IOException("refusing to overwrite output");
        byte[] bytes=Files.readAllBytes(input);
        if (!sha(bytes).equals(ORIGINAL_SHA)) throw new IOException("original Flash.class SHA-256 differs");
        ClassReader reader=new ClassReader(bytes);
        if (!reader.getClassName().equals(FLASH)) throw new IOException("wrong original class");
        ClassWriter writer=new ClassWriter(reader,0);
        final int[] methods={0}, switches={0};
        ClassVisitor cv=new ClassVisitor(ASM6,writer) {
            @Override public MethodVisitor visitMethod(int access,String name,String desc,String sig,String[] exceptions) {
                MethodVisitor out=super.visitMethod(access,name,desc,sig,exceptions);
                if (!name.equals("\u014d") || !desc.equals("(I)I") || (access & ACC_PRIVATE)==0) return out;
                methods[0]++;
                return new MethodVisitor(ASM6,out) {
                    Label extension=new Label(), branch=new Label(), callMethod=new Label(), unknown=new Label(), originalDefault;
                    @Override public void visitCode() {
                        super.visitCode();
                        // Resolve the context automatically at each action-list entry.
                        // The original ScriptPlayer parsed the SWF version; no caller
                        // installs a stack or chooses a special compatibility mode.
                        super.visitVarInsn(ALOAD,0);
                        super.visitVarInsn(ALOAD,0);
                        super.visitFieldInsn(GETFIELD,FLASH,FIELD,"L"+CONTEXT+";");
                        super.visitVarInsn(ALOAD,0);
                        super.visitFieldInsn(GETFIELD,FLASH,"\u00f0","L"+PLAYER+";");
                        super.visitMethodInsn(INVOKESTATIC,CONTEXT,"update",
                            "(L"+CONTEXT+";L"+PLAYER+";)L"+CONTEXT+";",false);
                        super.visitFieldInsn(PUTFIELD,FLASH,FIELD,"L"+CONTEXT+";");
                    }
                    @Override public void visitLookupSwitchInsn(Label dflt,int[] keys,Label[] labels) {
                        int[] old={6,7,9,129,131,138};
                        if (originalDefault!=null || !Arrays.equals(keys,old))
                            throw new IllegalStateException("unexpected Flash action switch");
                        switches[0]++;
                        originalDefault=dflt;
                        int[] changed={6,7,9,10,11,12,13,16,17,18,19,20,21,23,28,29,33,41,49,50,51,53,54,55,63,68,71,72,73,74,75,76,77,80,81,82,96,97,98,99,100,101,129,131,135,136,138,150,153,157};
                        Label[] targets=new Label[changed.length];
                        for (int i=0;i<changed.length;i++) {
                            int index=Arrays.binarySearch(keys,changed[i]);
                            targets[i]=index>=0 ? labels[index] :
                                (changed[i]==153 || changed[i]==157 ? branch :
                                 changed[i]==82 ? callMethod : extension);
                        }
                        super.visitLookupSwitchInsn(unknown,changed,targets);
                    }
                    @Override public void visitMaxs(int maxStack,int maxLocals) {
                        if (originalDefault==null || maxStack<5 || maxLocals!=11)
                            throw new IllegalStateException("unexpected Flash action method layout");
                        // Flash 1-3 preserve the original switch's default;
                        // SWF 4/5 use their automatically selected stack.
                        super.visitLabel(extension);
                        super.visitVarInsn(ALOAD,0);
                        super.visitFieldInsn(GETFIELD,FLASH,FIELD,"L"+CONTEXT+";");
                        super.visitMethodInsn(INVOKEVIRTUAL,CONTEXT,"stack","()L"+STACK+";",false);
                        super.visitJumpInsn(IFNULL,originalDefault);
                        super.visitVarInsn(ALOAD,0);
                        super.visitFieldInsn(GETFIELD,FLASH,FIELD,"L"+CONTEXT+";");
                        super.visitMethodInsn(INVOKEVIRTUAL,CONTEXT,"stack","()L"+STACK+";",false);
                        super.visitVarInsn(ILOAD,6);
                        super.visitVarInsn(ALOAD,4);
                        super.visitFieldInsn(GETFIELD,PARSER,"\u00c1","[B");
                        super.visitVarInsn(ALOAD,4);
                        super.visitFieldInsn(GETFIELD,PARSER,"\u00c2","I");
                        super.visitVarInsn(ILOAD,7);
                        super.visitMethodInsn(INVOKEVIRTUAL,STACK,"apply","(I[BII)Z",false);
                        super.visitJumpInsn(IFNE,originalDefault);
                        refuse("Unsupported or malformed Flash action");
                        // CallMethod is player-bound, not a detached primitive
                        // stack operation. The context admits the checked root
                        // calls and refuses unsafe or unsupported cases.
                        super.visitLabel(callMethod);
                        super.visitVarInsn(ALOAD,0);
                        super.visitFieldInsn(GETFIELD,FLASH,FIELD,"L"+CONTEXT+";");
                        super.visitMethodInsn(INVOKEVIRTUAL,CONTEXT,"stack","()L"+STACK+";",false);
                        super.visitJumpInsn(IFNULL,originalDefault);
                        super.visitVarInsn(ALOAD,0);
                        super.visitFieldInsn(GETFIELD,FLASH,FIELD,"L"+CONTEXT+";");
                        super.visitVarInsn(ALOAD,0);
                        super.visitVarInsn(ILOAD,7);
                        super.visitMethodInsn(INVOKEVIRTUAL,CONTEXT,"callRootMethod","(L"+FLASH+";I)Z",false);
                        super.visitJumpInsn(IFNE,originalDefault);
                        refuse("Unsupported or unsafe Flash CallMethod");
                        // Resolve forward If/Jump using the current original
                        // action-list start. The target replaces local 8, which
                        // the original loop assigns back to SParser's cursor.
                        super.visitLabel(branch);
                        super.visitVarInsn(ALOAD,0);
                        super.visitFieldInsn(GETFIELD,FLASH,FIELD,"L"+CONTEXT+";");
                        super.visitMethodInsn(INVOKEVIRTUAL,CONTEXT,"stack","()L"+STACK+";",false);
                        super.visitJumpInsn(IFNULL,originalDefault);
                        super.visitVarInsn(ALOAD,0);
                        super.visitFieldInsn(GETFIELD,FLASH,FIELD,"L"+CONTEXT+";");
                        super.visitMethodInsn(INVOKEVIRTUAL,CONTEXT,"stack","()L"+STACK+";",false);
                        super.visitVarInsn(ILOAD,6);
                        super.visitVarInsn(ALOAD,4);
                        super.visitFieldInsn(GETFIELD,PARSER,"\u00c1","[B");
                        super.visitVarInsn(ALOAD,0);
                        super.visitFieldInsn(GETFIELD,FLASH,"\u00f0","L"+PLAYER+";");
                        super.visitFieldInsn(GETFIELD,PLAYER,"\u0132","[I");
                        super.visitVarInsn(ILOAD,3);
                        super.visitInsn(IALOAD);
                        super.visitVarInsn(ALOAD,4);
                        super.visitFieldInsn(GETFIELD,PARSER,"\u00c2","I");
                        super.visitVarInsn(ILOAD,7);
                        super.visitMethodInsn(INVOKEVIRTUAL,STACK,"branch","(I[BIII)I",false);
                        super.visitVarInsn(ISTORE,8);
                        Label validBranch=new Label();
                        super.visitVarInsn(ILOAD,8);
                        super.visitJumpInsn(IFGE,validBranch);
                        refuse("Unsupported or malformed Flash branch");
                        super.visitLabel(validBranch);
                        super.visitJumpInsn(GOTO,originalDefault);
                        // Unknown action with a Flash 5 context refuses rather
                        // than pretending it was successfully interpreted.
                        super.visitLabel(unknown);
                        super.visitVarInsn(ALOAD,0);
                        super.visitFieldInsn(GETFIELD,FLASH,FIELD,"L"+CONTEXT+";");
                        super.visitMethodInsn(INVOKEVIRTUAL,CONTEXT,"stack","()L"+STACK+";",false);
                        super.visitJumpInsn(IFNULL,originalDefault);
                        refuse("Unsupported Flash action");
                        super.visitMaxs(Math.max(maxStack,6),maxLocals);
                    }
                    private void refuse(String message) {
                        super.visitTypeInsn(NEW,"java/lang/IllegalStateException");
                        super.visitInsn(DUP);
                        super.visitLdcInsn(message);
                        super.visitMethodInsn(INVOKESPECIAL,"java/lang/IllegalStateException","<init>","(Ljava/lang/String;)V",false);
                        super.visitInsn(ATHROW);
                    }
                };
            }
            @Override public void visitEnd() {
                if (methods[0]!=1 || switches[0]!=1) throw new IllegalStateException("action method/switch not uniquely found");
                super.visitField(ACC_PRIVATE,FIELD,"L"+CONTEXT+";",null,null).visitEnd();
                super.visitEnd();
            }
        };
        reader.accept(cv,0);
        byte[] result=writer.toByteArray();
        Path parent=output.toAbsolutePath().getParent();
        if (parent!=null) Files.createDirectories(parent);
        Files.write(output,result,java.nio.file.StandardOpenOption.CREATE_NEW);
        System.out.println("original="+ORIGINAL_SHA);
        System.out.println("upgraded="+sha(result));
        System.out.println("automatic bounded action switch extended; original input untouched");
    }
}
