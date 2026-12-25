// JDK-only experiment: retarget the SHA-pinned original Sound's six audio
// references into the experimental bridge. Output is for isolated tests only;
// it is not the normal upgraded Sound class or a Magnolia runtime service.
import java.nio.file.Files;
import java.nio.file.Path;
import java.nio.file.Paths;
import java.security.MessageDigest;
import jdk.internal.org.objectweb.asm.*;

public final class Flash5ExperimentalSoundTransformer implements Opcodes {
    private static final String OWNER="com/macromedia/flash/Sound";
    private static final String SHA="71e0f00a4892a2f8f01fc954e11d72b9d0e98385ddc768573f43263dd7efa933";
    private static String sha(byte[] bytes) throws Exception {
        StringBuilder b=new StringBuilder();
        for (byte x:MessageDigest.getInstance("SHA-256").digest(bytes)) b.append(String.format("%02x",x&255));
        return b.toString();
    }
    public static void main(String[] args) throws Exception {
        if (args.length!=2) throw new IllegalArgumentException("input Sound.class and new output path required");
        Path input=Paths.get(args[0]),output=Paths.get(args[1]);
        if (Files.exists(output)) throw new IllegalStateException("refusing to overwrite output");
        byte[] bytes=Files.readAllBytes(input);
        if (!sha(bytes).equals(SHA)) throw new IllegalStateException("original Sound.class SHA-256 differs");
        ClassReader reader=new ClassReader(bytes);
        if (!reader.getClassName().equals(OWNER)) throw new IllegalStateException("wrong class");
        ClassWriter writer=new ClassWriter(reader,0);
        final int[] seen={0,0};
        final int[] audio={0,0,0}; // singleton reads, starts, stops
        ClassVisitor cv=new ClassVisitor(ASM6,writer) {
            public FieldVisitor visitField(int access,String name,String desc,String sig,Object value) {
                if (name.equals("\u00ee") && desc.equals("Ljava/lang/Thread;")) seen[0]++;
                if (name.equals("\u00ed") && desc.equals("Lcom/macromedia/flash/SoundMixer;")) seen[1]++;
                return super.visitField(access,name,desc,sig,value);
            }
            public MethodVisitor visitMethod(int access,String name,String desc,String sig,String[] exceptions) {
                MethodVisitor out=super.visitMethod(access,name,desc,sig,exceptions);
                return new MethodVisitor(ASM6,out) {
                    public void visitFieldInsn(int op,String owner,String field,String type) {
                        if (owner.equals("sun/audio/AudioPlayer")) {
                            if (op!=GETSTATIC || !field.equals("player") || !type.equals("Lsun/audio/AudioPlayer;"))
                                throw new IllegalStateException("unexpected AudioPlayer field reference");
                            audio[0]++;
                            super.visitFieldInsn(op,"com/macromedia/flash/FlashAudioPlayer",field,
                                "Lcom/macromedia/flash/FlashAudioPlayer;");
                            return;
                        }
                        super.visitFieldInsn(op,owner,field,type);
                    }
                    public void visitMethodInsn(int op,String owner,String method,String type,boolean itf) {
                        if (owner.equals("sun/audio/AudioPlayer")) {
                            if (op!=INVOKEVIRTUAL || itf || !type.equals("(Ljava/io/InputStream;)V") ||
                                !(method.equals("start") || method.equals("stop")))
                                throw new IllegalStateException("unexpected AudioPlayer method reference");
                            audio[method.equals("start") ? 1 : 2]++;
                            super.visitMethodInsn(op,"com/macromedia/flash/FlashAudioPlayer",method,type,false);
                            return;
                        }
                        super.visitMethodInsn(op,owner,method,type,itf);
                    }
                };
            }
            public void visitEnd() {
                if (seen[0]!=1 || seen[1]!=1 || audio[0]!=6 || audio[1]!=5 || audio[2]!=1)
                    throw new IllegalStateException("unexpected Sound fields or AudioPlayer call sites");
                MethodVisitor m=super.visitMethod(ACC_FINAL|ACC_SYNCHRONIZED,"__flash5Idle","()Z",null,null);
                m.visitCode(); Label busy=new Label();
                m.visitVarInsn(ALOAD,0);m.visitFieldInsn(GETFIELD,OWNER,"\u00ee","Ljava/lang/Thread;");
                m.visitJumpInsn(IFNONNULL,busy);
                m.visitVarInsn(ALOAD,0);m.visitFieldInsn(GETFIELD,OWNER,"\u00ed","Lcom/macromedia/flash/SoundMixer;");
                m.visitJumpInsn(IFNONNULL,busy);m.visitInsn(ICONST_1);m.visitInsn(IRETURN);
                m.visitLabel(busy);m.visitFrame(F_SAME,0,null,0,null);m.visitInsn(ICONST_0);m.visitInsn(IRETURN);
                m.visitMaxs(1,1);m.visitEnd();super.visitEnd();
            }
        };
        reader.accept(cv,0);
        Files.createDirectories(output.toAbsolutePath().getParent());
        Files.write(output,writer.toByteArray(),java.nio.file.StandardOpenOption.CREATE_NEW);
        System.out.println("original="+SHA);System.out.println("upgraded="+sha(writer.toByteArray()));
    }
}
